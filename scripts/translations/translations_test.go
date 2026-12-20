package main

import (
	"os"
	"strings"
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
		}{{f.pages, catalog.Pages}, {f.scripts, catalog.Scripts}, {f.medals, catalog.Medals}} {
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

func TestProblems(t *testing.T) {
	const unmarked, notWrittenOut = "isn't marked with .T", "write the text out"
	template := func(f *found, code string) error {
		return f.readTemplate("x.html", `{{ define "tpl" }}`+code+`{{ end }}`)
	}
	script := func(f *found, code string) error { return f.readScript("x.js", code) }
	for _, c := range []struct {
		read          func(*found, string) error
		code, problem string
	}{
		{template, `<p>{{ .T "Hi" }}</p>`, ""},
		{template, `<p>Hi there</p>`, unmarked},
		{template, `<p>{{ if .X }}Yes{{ else }}{{ .T "No" }}{{ end }}</p>`, unmarked},
		{template, `<img alt="A cat">`, unmarked},
		{template, `<input type="submit" value="Delete">`, unmarked},
		{template, `<input type="text" value="{{ .Name }}">`, ""},
		{template, `<script>var x = "Hi there";</script>`, ""},
		{template, `<p>Akatsuki, osu!</p>`, ""},
		{template, `<p>{{ .T .Title }}</p>`, notWrittenOut},
		{template, `<p>{{ (index . 0).T .Title }}</p>`, notWrittenOut},
		{script, `T("Hi");`, ""},
		{script, `T('{{ n }} maps', { n: 5 });`, ""},
		{script, `T(message);`, notWrittenOut},
		{script, `T("Hi " + name);`, notWrittenOut},
	} {
		f := &found{}
		if err := c.read(f, c.code); err != nil {
			t.Fatal(err)
		}
		got := strings.Join(f.problems, "; ")
		if c.problem == "" && got != "" || !strings.Contains(got, c.problem) {
			t.Errorf("%s: got %q, want %q", c.code, got, c.problem)
		}
	}
}
