package main

import (
	"os"
	"testing"

	"github.com/osuAkatsuki/hanayo/internal/locale"
)

func TestEveryTextIsTranslated(t *testing.T) {
	if err := os.Chdir("../.."); err != nil {
		t.Fatal(err)
	}
	f, err := find()
	if err != nil {
		t.Fatal(err)
	}
	for _, problem := range f.problems {
		t.Error(problem)
	}
	const fix = "run: go run ./scripts/translations"
	for _, language := range locale.Languages {
		if language.Code == locale.Default {
			continue
		}
		catalog, err := readCatalog(language.Code)
		if err != nil {
			t.Fatal(err)
		}
		for _, part := range []struct {
			texts        texts
			translations map[string]string
		}{{f.pages, catalog.Pages}, {f.scripts, catalog.Scripts}} {
			for _, text := range part.texts {
				translated := part.translations[text.Text]
				if translated == "" {
					t.Errorf("%s: %q has no translation (%s)", language.Code, text.Text, fix)
				} else if err := check(text.Text, translated); err != nil {
					t.Errorf("%s: the translation of %q can't be used: %s", language.Code, text.Text, err)
				}
			}
			for text := range part.translations {
				if !part.texts.has(text) {
					t.Errorf("%s: %q isn't used there anymore (%s)", language.Code, text, fix)
				}
			}
		}
		if _, err := os.Stat("web/static/timeago-locale/jquery.timeago." + language.Code + ".js"); err != nil {
			t.Errorf("%s: base.html needs this file for the times on the page: %s", language.Code, err)
		}
	}
}

func TestCheck(t *testing.T) {
	for _, c := range []struct {
		text, translated string
		ok               bool
	}{
		{"%s set %s", "%s a fait %s", true},
		{"%s set %s", "%[2]s von %[1]s", true},
		{"%s set %s", "%[2]s von %s", false}, // %s is the third value here
		{"%s set %s", "%s", false},
		{"{{ months }} months", "{{ Monate }} Monate", false},
		{"{{- player }} left", "{{- player }} ging", true},
		{"<b>Hi</b>", "<b>Hallo</b>", true},
		{"<b>Hi</b>", "Hallo", false},
		{"<a href='/doc'>Docs</a>", "<a href='/dok'>Doku</a>", false},
		{"727% better", "727 % besser", true},
		{"Save", "", false},
	} {
		if err := check(c.text, c.translated); (err == nil) != c.ok {
			t.Errorf("%q as %q: %v", c.text, c.translated, err)
		}
	}
}
