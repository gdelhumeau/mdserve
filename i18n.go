package main

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// messages holds every user-facing text in one language.
type messages struct {
	// command line
	Usage, PortFlag, OpenFlag, LangFlag     string
	BadFolder, NoPort, BadLang, BannerLines string

	// web page
	Lang, ShowFiles, Files, Filter, NoMatch string
	EmptyTitle, EmptyBefore, EmptyAfter     string
	Modified, OnThisPage, AnchorLabel       string
	DateLayout                              string
	Callouts                                map[string]string
}

var languages = map[string]*messages{"en": &english, "fr": &french}

var english = messages{
	Usage: "Usage: mdserve [options] [folder]\n\n" +
		"Renders the Markdown files of a folder nicely\n" +
		"(default: the current folder).\n\nOptions:\n",
	PortFlag:    "port to listen on (the next free one is used if it is taken)",
	OpenFlag:    "open the browser on startup",
	LangFlag:    "interface language: en, fr or auto (from the system locale)",
	BadFolder:   "\"%s\" is not a readable folder",
	NoPort:      "cannot open a port starting from %d: %v",
	BadLang:     "unknown language \"%s\" (expected en, fr or auto)",
	BannerLines: "\n  📖 mdserve\n\n  Folder:  %s\n  Address: %s\n\n  Ctrl+C to stop.\n\n",

	Lang:        "en",
	ShowFiles:   "Show the file list",
	Files:       "Files",
	Filter:      "Filter files…",
	NoMatch:     "No matching file.",
	EmptyTitle:  "No Markdown file",
	EmptyBefore: "Add",
	EmptyAfter:  "files to this folder: the page will update by itself.",
	Modified:    "modified",
	OnThisPage:  "On this page",
	AnchorLabel: "Link to this section",
	DateLayout:  "2 Jan 2006 at 15:04",
	Callouts: map[string]string{
		"note": "Note", "info": "Info", "tip": "Tip", "hint": "Tip",
		"summary": "Summary", "abstract": "Summary", "tldr": "TL;DR",
		"important": "Important", "warning": "Warning", "caution": "Caution",
		"attention": "Attention", "danger": "Danger", "error": "Error",
		"question": "Question", "faq": "Question", "help": "Question",
		"example": "Example", "quote": "Quote", "cite": "Quote",
		"success": "Success", "check": "Success", "done": "Success",
		"failure": "Failure", "fail": "Failure", "bug": "Bug", "todo": "To do",
	},
}

var french = messages{
	Usage: "Usage : mdserve [options] [dossier]\n\n" +
		"Affiche joliment les fichiers Markdown d'un dossier\n" +
		"(par défaut : le dossier courant).\n\nOptions :\n",
	PortFlag:    "port d'écoute (le suivant libre est utilisé s'il est occupé)",
	OpenFlag:    "ouvrir le navigateur au démarrage",
	LangFlag:    "langue de l'interface : en, fr ou auto (selon la locale du système)",
	BadFolder:   "« %s » n'est pas un dossier lisible",
	NoPort:      "impossible d'ouvrir un port à partir de %d : %v",
	BadLang:     "langue « %s » inconnue (en, fr ou auto)",
	BannerLines: "\n  📖 mdserve\n\n  Dossier : %s\n  Adresse : %s\n\n  Ctrl+C pour arrêter.\n\n",

	Lang:        "fr",
	ShowFiles:   "Afficher la liste des fichiers",
	Files:       "Fichiers",
	Filter:      "Filtrer les fichiers…",
	NoMatch:     "Aucun fichier ne correspond.",
	EmptyTitle:  "Aucun fichier Markdown",
	EmptyBefore: "Ajoutez des fichiers",
	EmptyAfter:  "dans ce dossier : la page se mettra à jour toute seule.",
	Modified:    "modifié le",
	OnThisPage:  "Sur cette page",
	AnchorLabel: "Lien vers cette section",
	DateLayout:  "02/01/2006 à 15h04",
	Callouts: map[string]string{
		"note": "Note", "info": "Info", "tip": "Astuce", "hint": "Astuce",
		"summary": "Résumé", "abstract": "Résumé", "tldr": "En bref",
		"important": "Important", "warning": "Attention", "caution": "Attention",
		"attention": "Attention", "danger": "Danger", "error": "Erreur",
		"question": "Question", "faq": "Question", "help": "Question",
		"example": "Exemple", "quote": "Citation", "cite": "Citation",
		"success": "Succès", "check": "Succès", "done": "Succès",
		"failure": "Échec", "fail": "Échec", "bug": "Bug", "todo": "À faire",
	},
}

// detectLang picks the language from the POSIX locale variables, in their
// usual order of precedence. fallback is only called when none of them is set.
func detectLang(getenv func(string) string, fallback func() string) string {
	locale := ""
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if locale = getenv(name); locale != "" {
			break
		}
	}
	if locale == "" {
		locale = fallback()
	}
	if strings.HasPrefix(strings.ToLower(locale), "fr") {
		return "fr"
	}
	return "en"
}

// macLocale returns the macOS system locale, for terminals that set no
// locale variable.
func macLocale() string {
	if runtime.GOOS != "darwin" {
		return ""
	}
	out, _ := exec.Command("defaults", "read", "-g", "AppleLocale").Output()
	return strings.TrimSpace(string(out))
}

func systemLang() string { return detectLang(os.Getenv, macLocale) }
