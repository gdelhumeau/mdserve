// mdserve — petit serveur web local qui affiche joliment les fichiers
// Markdown d'un dossier. Tout (styles, scripts, Mermaid) est embarqué dans
// le binaire : il suffit de le lancer.
package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"hash/fnv"
	"html/template"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
)

//go:embed static
var staticFS embed.FS

//go:embed page.html
var pageHTML string

const (
	maxDepth = 6    // profondeur maximale de sous-dossiers explorés
	maxFiles = 5000 // garde-fou si on lance mdserve dans un très gros dossier
)

// Dossiers jamais explorés (en plus des dossiers cachés « .xxx »).
var skipDirs = map[string]bool{"node_modules": true, "Library": true}

type server struct {
	dir  string
	name string
	root *os.Root
	md   goldmark.Markdown
	page *template.Template
}

type mdFile struct {
	Rel     string // chemin relatif, séparé par « / »
	Dir     string // dossier relatif, "" pour la racine
	Name    string // nom affiché (sans extension)
	ModTime time.Time
	Size    int64
}

type navItem struct {
	Name, URL string
	Active    bool
}

type navGroup struct {
	Dir   string
	Files []navItem
}

type pageData struct {
	Site, Title, Path, Modified, Stamp string
	Groups                             []navGroup
	Content                            template.HTML
	HasMermaid, Empty                  bool
}

func main() {
	port := flag.Int("port", 8765, "port d'écoute (le suivant libre est utilisé s'il est occupé)")
	openBrowserFlag := flag.Bool("open", true, "ouvrir le navigateur au démarrage")
	flag.Usage = func() {
		fmt.Fprint(os.Stderr, "Usage : mdserve [options] [dossier]\n\n"+
			"Affiche joliment les fichiers Markdown d'un dossier\n"+
			"(par défaut : le dossier courant).\n\nOptions :\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	dir := "."
	if flag.NArg() > 0 {
		dir = flag.Arg(0)
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		log.Fatal(err)
	}
	if st, err := os.Stat(abs); err != nil || !st.IsDir() {
		log.Fatalf("« %s » n'est pas un dossier lisible", abs)
	}
	root, err := os.OpenRoot(abs)
	if err != nil {
		log.Fatal(err)
	}

	s := &server{
		dir:  abs,
		name: filepath.Base(abs),
		root: root,
		md: goldmark.New(
			goldmark.WithExtensions(extension.GFM, extension.Footnote),
			goldmark.WithParserOptions(parser.WithAutoHeadingID()),
			// Un simple retour à la ligne est conservé, comme dans Obsidian.
			goldmark.WithRendererOptions(html.WithUnsafe(), html.WithHardWraps()),
		),
		page: template.Must(template.New("page").Parse(pageHTML)),
	}

	static, _ := fs.Sub(staticFS, "static")
	assets := http.StripPrefix("/assets/", http.FileServer(http.FS(static)))

	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/view/", s.handleView)
	mux.HandleFunc("/api/stamp", s.handleStamp)
	mux.HandleFunc("/assets/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "mermaid.min.js") {
			w.Header().Set("Cache-Control", "public, max-age=86400")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		assets.ServeHTTP(w, r)
	})

	ln, err := listen(*port)
	if err != nil {
		log.Fatalf("impossible d'ouvrir un port à partir de %d : %v", *port, err)
	}
	addr := fmt.Sprintf("http://127.0.0.1:%d/", ln.Addr().(*net.TCPAddr).Port)
	fmt.Printf("\n  📖 mdserve\n\n  Dossier : %s\n  Adresse : %s\n\n  Ctrl+C pour arrêter.\n\n", abs, addr)

	if *openBrowserFlag {
		go openBrowser(addr)
	}
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(srv.Serve(ln))
}

// ---------------------------------------------------------------- handlers

func (s *server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	files := s.scan()
	if len(files) > 0 {
		http.Redirect(w, r, viewURL(files[0].Rel), http.StatusFound)
		return
	}
	s.render(w, pageData{Site: s.name, Title: s.name, Empty: true, Stamp: stamp(files)})
}

func (s *server) handleStamp(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(map[string]string{"stamp": stamp(s.scan())})
}

func (s *server) handleView(w http.ResponseWriter, r *http.Request) {
	rel := strings.TrimPrefix(path.Clean("/"+strings.TrimPrefix(r.URL.Path, "/view/")), "/")
	if rel == "" {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	for _, seg := range strings.Split(rel, "/") {
		if strings.HasPrefix(seg, ".") {
			http.NotFound(w, r)
			return
		}
	}

	// os.Root interdit de sortir du dossier servi (« .. », liens symboliques…).
	f, err := s.root.Open(filepath.FromSlash(rel))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}

	// Images et autres fichiers référencés par le Markdown.
	if !isMarkdown(rel) {
		http.ServeContent(w, r, info.Name(), info.ModTime(), f)
		return
	}

	src, err := io.ReadAll(f)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	content, hasMermaid, err := s.convert(src)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	files := s.scan()
	name := strings.TrimSuffix(path.Base(rel), path.Ext(rel))
	s.render(w, pageData{
		Site:       s.name,
		Title:      name,
		Path:       rel,
		Modified:   frenchDate(info.ModTime()),
		Stamp:      stamp(files),
		Groups:     groupFiles(files, rel),
		Content:    template.HTML(content),
		HasMermaid: hasMermaid,
	})
}

func (s *server) render(w http.ResponseWriter, d pageData) {
	var buf bytes.Buffer
	if err := s.page.Execute(&buf, d); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	buf.WriteTo(w)
}

// ---------------------------------------------------------------- markdown

var (
	mermaidRe = regexp.MustCompile(`(?s)<pre><code class="language-mermaid">(.*?)</code></pre>`)
	// Encadrés façon Obsidian / GitHub : « > [!info] Titre »
	calloutRe = regexp.MustCompile(`<blockquote>\s*<p>\[!([A-Za-z]+)\][+-]?[ \t]*([^\n]*?)(?:<br\s*/?>)?(</p>|\n)`)
)

var calloutTitles = map[string]string{
	"note": "Note", "info": "Info", "tip": "Astuce", "hint": "Astuce",
	"summary": "Résumé", "abstract": "Résumé", "tldr": "En bref",
	"important": "Important", "warning": "Attention", "caution": "Attention",
	"attention": "Attention", "danger": "Danger", "error": "Erreur",
	"question": "Question", "faq": "Question", "help": "Question",
	"example": "Exemple", "quote": "Citation", "cite": "Citation",
	"success": "Succès", "check": "Succès", "done": "Succès",
	"failure": "Échec", "fail": "Échec", "bug": "Bug", "todo": "À faire",
}

func (s *server) convert(src []byte) (string, bool, error) {
	var buf bytes.Buffer
	ctx := parser.NewContext(parser.WithIDs(&headingIDs{seen: map[string]bool{}}))
	if err := s.md.Convert(src, &buf, parser.WithContext(ctx)); err != nil {
		return "", false, err
	}
	out := buf.String()

	hasMermaid := mermaidRe.MatchString(out)
	out = mermaidRe.ReplaceAllString(out, `<pre class="mermaid">$1</pre>`)

	out = calloutRe.ReplaceAllStringFunc(out, func(m string) string {
		sm := calloutRe.FindStringSubmatch(m)
		kind := strings.ToLower(sm[1])
		title := strings.TrimSpace(sm[2])
		if title == "" {
			if title = calloutTitles[kind]; title == "" {
				title = sm[1]
			}
		}
		res := fmt.Sprintf(`<blockquote class="callout" data-callout="%s"><div class="callout-title">%s</div>`, kind, title)
		if sm[3] == "\n" { // le texte continue dans le même paragraphe
			res += "<p>"
		}
		return res
	})

	// Tableaux défilables horizontalement sur petit écran.
	out = strings.ReplaceAll(out, "<table>", `<div class="table-wrap"><table>`)
	out = strings.ReplaceAll(out, "</table>", "</table></div>")
	return out, hasMermaid, nil
}

// headingIDs génère des ancres lisibles qui gardent les accents
// (« Les saisons en médecine » → « les-saisons-en-médecine »).
type headingIDs struct{ seen map[string]bool }

func (h *headingIDs) Generate(value []byte, _ ast.NodeKind) []byte {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(string(value)) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			dash = false
			b.WriteRune(r)
		} else {
			dash = true
		}
	}
	base := b.String()
	if base == "" {
		base = "section"
	}
	id := base
	for i := 1; h.seen[id]; i++ {
		id = fmt.Sprintf("%s-%d", base, i)
	}
	h.seen[id] = true
	return []byte(id)
}

func (h *headingIDs) Put(value []byte) { h.seen[string(value)] = true }

// ---------------------------------------------------------------- fichiers

func (s *server) scan() []mdFile {
	var files []mdFile
	filepath.WalkDir(s.dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == s.dir {
				return err
			}
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if p == s.dir {
			return nil
		}
		name := d.Name()
		if strings.HasPrefix(name, ".") || (d.IsDir() && skipDirs[name]) {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(s.dir, p)
		if d.IsDir() {
			if strings.Count(rel, string(filepath.Separator))+1 >= maxDepth {
				return fs.SkipDir
			}
			return nil
		}
		if !isMarkdown(name) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		dir := path.Dir(rel)
		if dir == "." {
			dir = ""
		}
		files = append(files, mdFile{
			Rel: rel, Dir: dir,
			Name:    strings.TrimSuffix(name, filepath.Ext(name)),
			ModTime: info.ModTime(), Size: info.Size(),
		})
		if len(files) >= maxFiles {
			return fs.SkipAll
		}
		return nil
	})
	sort.Slice(files, func(i, j int) bool {
		a, b := files[i], files[j]
		if a.Dir != b.Dir {
			if a.Dir == "" || b.Dir == "" {
				return a.Dir == ""
			}
			return naturalLess(a.Dir, b.Dir)
		}
		return naturalLess(a.Name, b.Name)
	})
	return files
}

func groupFiles(files []mdFile, active string) []navGroup {
	var groups []navGroup
	for _, f := range files {
		if len(groups) == 0 || groups[len(groups)-1].Dir != f.Dir {
			groups = append(groups, navGroup{Dir: f.Dir})
		}
		g := &groups[len(groups)-1]
		g.Files = append(g.Files, navItem{Name: f.Name, URL: viewURL(f.Rel), Active: f.Rel == active})
	}
	return groups
}

// stamp résume l'état du dossier : il change dès qu'un fichier Markdown est
// ajouté, supprimé ou modifié (sert au rechargement automatique).
func stamp(files []mdFile) string {
	h := fnv.New64a()
	for _, f := range files {
		fmt.Fprintf(h, "%s|%d|%d\n", f.Rel, f.ModTime.UnixNano(), f.Size)
	}
	return fmt.Sprintf("%016x", h.Sum64())
}

func viewURL(rel string) string {
	parts := strings.Split(rel, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return "/view/" + strings.Join(parts, "/")
}

func isMarkdown(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".md", ".markdown":
		return true
	}
	return false
}

func frenchDate(t time.Time) string {
	return fmt.Sprintf("%02d/%02d/%d à %02dh%02d", t.Day(), t.Month(), t.Year(), t.Hour(), t.Minute())
}

// naturalLess trie « 2 - … » avant « 10 - … ».
func naturalLess(a, b string) bool {
	a, b = strings.ToLower(a), strings.ToLower(b)
	for a != "" && b != "" {
		if isDigit(a[0]) && isDigit(b[0]) {
			na, ra := leadingDigits(a)
			nb, rb := leadingDigits(b)
			ta, tb := strings.TrimLeft(na, "0"), strings.TrimLeft(nb, "0")
			if len(ta) != len(tb) {
				return len(ta) < len(tb)
			}
			if ta != tb {
				return ta < tb
			}
			a, b = ra, rb
			continue
		}
		ca, sa := utf8.DecodeRuneInString(a)
		cb, sb := utf8.DecodeRuneInString(b)
		if ca != cb {
			return ca < cb
		}
		a, b = a[sa:], b[sb:]
	}
	return len(a) < len(b)
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func leadingDigits(s string) (string, string) {
	i := 0
	for i < len(s) && isDigit(s[i]) {
		i++
	}
	return s[:i], s[i:]
}

// ---------------------------------------------------------------- système

func listen(port int) (net.Listener, error) {
	var lastErr error
	for p := port; p < port+20; p++ {
		ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", p))
		if err == nil {
			return ln, nil
		}
		lastErr = err
	}
	return nil, lastErr
}

func openBrowser(u string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", u)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	default:
		cmd = exec.Command("xdg-open", u)
	}
	_ = cmd.Start()
}
