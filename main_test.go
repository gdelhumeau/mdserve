package main

import (
	"html/template"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestDetectLang(t *testing.T) {
	cases := []struct {
		env    map[string]string
		system string
		want   string
	}{
		{map[string]string{"LANG": "fr_FR.UTF-8"}, "", "fr"},
		{map[string]string{"LANG": "en_US.UTF-8"}, "fr_FR", "en"},
		{map[string]string{"LANG": "fr_FR.UTF-8", "LC_ALL": "C"}, "", "en"},
		{map[string]string{"LANG": "en_US.UTF-8", "LC_MESSAGES": "fr_CA.UTF-8"}, "", "fr"},
		{map[string]string{}, "fr_FR", "fr"},
		{map[string]string{}, "", "en"},
	}
	for _, c := range cases {
		got := detectLang(func(k string) string { return c.env[k] }, func() string { return c.system })
		if got != c.want {
			t.Errorf("env %v, system %q: got %q, want %q", c.env, c.system, got, c.want)
		}
	}
}

func TestEveryMessageIsTranslated(t *testing.T) {
	for lang, m := range languages {
		v := reflect.ValueOf(*m)
		for i := range v.NumField() {
			if v.Field(i).IsZero() {
				t.Errorf("%s: %s is empty", lang, v.Type().Field(i).Name)
			}
		}
		for kind := range english.Callouts {
			if m.Callouts[kind] == "" {
				t.Errorf("%s: no callout title for %q", lang, kind)
			}
		}
	}
}

func TestPageFollowsLanguage(t *testing.T) {
	for _, c := range []struct {
		m    *messages
		want []string
	}{
		{&english, []string{`lang="en"`, "Filter files…", "No Markdown file"}},
		{&french, []string{`lang="fr"`, "Filtrer les fichiers…", "Aucun fichier Markdown"}},
	} {
		s := &server{t: c.m, page: template.Must(template.New("page").Parse(pageHTML))}
		w := httptest.NewRecorder()
		s.render(w, pageData{Empty: true})
		for _, want := range c.want {
			if !strings.Contains(w.Body.String(), want) {
				t.Errorf("%s: %q missing from page", c.m.Lang, want)
			}
		}
	}
}

func TestDateFormat(t *testing.T) {
	d := time.Date(2026, 3, 5, 9, 7, 0, 0, time.UTC)
	if got := d.Format(french.DateLayout); got != "05/03/2026 à 09h07" {
		t.Errorf("fr: %q", got)
	}
	if got := d.Format(english.DateLayout); got != "5 Mar 2026 at 09:07" {
		t.Errorf("en: %q", got)
	}
}
