package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	goparser "go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"text/template/parse"

	"golang.org/x/net/html"
)

// source is an English text, and the first file that uses it.
type source struct {
	Text string `json:"text"`
	File string `json:"used_in"`
}

// texts are in the order in which they were found, so that texts that belong together stay together.
type texts []source

func (t *texts) add(text, file string) {
	if !t.has(text) {
		*t = append(*t, source{text, file})
	}
}

func (t texts) has(text string) bool {
	for _, s := range t {
		if s.Text == text {
			return true
		}
	}
	return false
}

// found is what the source code has to translate. A text that both use is only in scripts.
type found struct {
	pages, scripts texts
	// medals are in the database, and medals.json is a copy of their texts.
	medals texts
	// problems are places with a text that can't be translated as it is.
	problems []string
}

// find reads the source code of the website, which is in the current directory.
func find() (*found, error) {
	f := &found{}
	for _, code := range []struct {
		folder, extension string
		read              func(file, content string) error
	}{
		{"web/templates", ".html", f.readTemplate},
		{"app", ".go", f.readGo},
		{"web/src/js", ".js", f.readScript},
	} {
		err := filepath.WalkDir(code.folder, func(file string, entry fs.DirEntry, err error) error {
			if err != nil || filepath.Ext(file) != code.extension || strings.HasSuffix(file, "_test.go") {
				return err
			}
			content, err := os.ReadFile(file)
			if err != nil {
				return err
			}
			return code.read(file, string(content))
		})
		if err != nil {
			return nil, err
		}
	}
	if err := f.readMedals(); err != nil {
		return nil, err
	}
	var onlyPages texts
	for _, text := range f.pages {
		if !f.scripts.has(text.Text) {
			onlyPages = append(onlyPages, text)
		}
	}
	f.pages = onlyPages
	return f, nil
}

func (f *found) readMedals() error {
	data, err := os.ReadFile("scripts/translations/medals.json")
	if err != nil {
		return err
	}
	var medals []struct{ Name, Description string }
	if err := json.Unmarshal(data, &medals); err != nil {
		return err
	}
	for _, medal := range medals {
		f.medals.add(medal.Name, "the name of a medal")
		f.medals.add(medal.Description, "the description of the medal above")
	}
	return nil
}

func (f *found) problem(file string, line int, format string, args ...interface{}) {
	f.problems = append(f.problems, fmt.Sprintf("%s:%d: ", file, line)+fmt.Sprintf(format, args...))
}

var titleBar = regexp.MustCompile(`(?m)^TitleBar=(.+)$`)

func (f *found) readTemplate(file, content string) error {
	for _, title := range titleBar.FindAllStringSubmatch(content, -1) {
		f.pages.add(title[1], file)
	}
	tree := parse.New(file)
	tree.Mode = parse.SkipFuncCheck
	trees := map[string]*parse.Tree{}
	if _, err := tree.Parse(content, "", "", trees); err != nil {
		return err
	}
	for _, t := range trees {
		if t.Root == nil {
			continue
		}
		var page strings.Builder
		f.walk(file, content, t.Root, &page)
		f.findUnmarked(file, page.String())
	}
	return nil
}

// action stands for a {{ }} in the HTML of a template.
const action = "\uE000"

// skipLines adds empty lines to page until it has as many as content has before position.
func skipLines(page *strings.Builder, content string, position int) {
	missing := strings.Count(content[:position], "\n") - strings.Count(page.String(), "\n")
	if missing > 0 {
		page.WriteString(strings.Repeat("\n", missing))
	}
}

// walk finds the texts of .T calls, and writes the HTML around them to page.
func (f *found) walk(file, content string, node parse.Node, page *strings.Builder) {
	pipe := func(p *parse.PipeNode) {
		if p == nil {
			return
		}
		for _, command := range p.Cmds {
			f.readCommand(file, content, command)
		}
	}
	list := func(l *parse.ListNode) {
		if l == nil {
			return
		}
		for _, n := range l.Nodes {
			f.walk(file, content, n, page)
		}
	}
	branch := func(b *parse.BranchNode) {
		pipe(b.Pipe)
		list(b.List)
		list(b.ElseList)
	}
	switch n := node.(type) {
	case *parse.ListNode:
		list(n)
	case *parse.TextNode:
		skipLines(page, content, int(n.Pos))
		page.Write(n.Text)
	case *parse.ActionNode:
		skipLines(page, content, int(n.Pos))
		page.WriteString(action)
		pipe(n.Pipe)
	case *parse.TemplateNode:
		pipe(n.Pipe)
	case *parse.IfNode:
		branch(&n.BranchNode)
	case *parse.RangeNode:
		branch(&n.BranchNode)
	case *parse.WithNode:
		branch(&n.BranchNode)
	}
}

func (f *found) readCommand(file, content string, command *parse.CommandNode) {
	for _, arg := range command.Args {
		if p, ok := arg.(*parse.PipeNode); ok {
			for _, c := range p.Cmds {
				f.readCommand(file, content, c)
			}
		}
	}
	var path []string
	switch n := command.Args[0].(type) {
	case *parse.FieldNode:
		path = n.Ident
	case *parse.VariableNode:
		path = n.Ident
	case *parse.ChainNode:
		path = n.Field
	}
	if len(path) == 0 || path[len(path)-1] != "T" {
		return
	}
	if len(command.Args) > 1 {
		if text, ok := command.Args[1].(*parse.StringNode); ok {
			f.pages.add(text.Text, file)
			return
		}
	}
	f.problem(file, 1+strings.Count(content[:command.Pos], "\n"), "write the text out in %s", command)
}

var (
	words = regexp.MustCompile(`\pL{2}`)
	// names are the same in every language. The last one is how icons are called.
	names = regexp.MustCompile(`Akatsuki|osu!|YouTube|Vanilla|Relax|Autopilot|\bSS\b|\bpp\b|me!|&\w+;|plane, left chevron, hand spock`)
)

// findUnmarked reports the texts that page shows without a .T call.
func (f *found) findUnmarked(file, page string) {
	line := 1
	report := func(text string) {
		for _, part := range strings.Split(text, action) {
			if words.MatchString(names.ReplaceAllString(part, "")) {
				before := strings.Split(text, part)[0] + part[:len(part)-len(strings.TrimLeft(part, " \n"))]
				f.problem(file, line+strings.Count(before, "\n"), "%q isn't marked with .T", strings.TrimSpace(part))
			}
		}
	}
	inCode := false
	for z := html.NewTokenizer(strings.NewReader(page)); ; {
		kind := z.Next()
		if kind == html.ErrorToken {
			return
		}
		raw := string(z.Raw())
		switch kind {
		case html.TextToken:
			if !inCode {
				report(raw)
			}
		case html.StartTagToken, html.SelfClosingTagToken, html.EndTagToken:
			tag := z.Token()
			isButton := false
			if tag.Data == "script" || tag.Data == "style" {
				inCode = kind == html.StartTagToken
			}
			for _, a := range tag.Attr {
				if a.Key == "type" && (a.Val == "submit" || a.Val == "button") {
					isButton = true
				}
			}
			for _, a := range tag.Attr {
				switch a.Key {
				case "value":
					if isButton {
						report(a.Val)
					}
				case "title", "placeholder", "alt", "aria-label", "data-tooltip", "data-content":
					report(a.Val)
				}
			}
		}
		line += strings.Count(raw, "\n")
	}
}

// translating are the functions of app/usecases/localisation that take an English text.
var translating = map[string]bool{"T": true, "TAfterEnglish": true, "Text": true}

func (f *found) readGo(file, content string) error {
	parsed, err := goparser.ParseFile(token.NewFileSet(), file, content, 0)
	if err != nil {
		return err
	}
	ast.Inspect(parsed, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		function, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || !translating[function.Sel.Name] {
			return true
		}
		for _, arg := range call.Args {
			if text, ok := goString(arg); ok {
				f.pages.add(text, file)
				break
			}
		}
		return true
	})
	return nil
}

// goString returns the value of a string that is written out, also in several parts.
func goString(e ast.Expr) (string, bool) {
	switch e := e.(type) {
	case *ast.BasicLit:
		text, err := strconv.Unquote(e.Value)
		return text, e.Kind == token.STRING && err == nil
	case *ast.BinaryExpr:
		x, okX := goString(e.X)
		y, okY := goString(e.Y)
		return x + y, e.Op == token.ADD && okX && okY
	}
	return "", false
}

var (
	scriptCall = regexp.MustCompile(`(function )?\bT\(\s*("(?:[^"\\\n]|\\.)*"|'(?:[^'\\\n]|\\.)*')?\s*([,)])?`)
	escaped    = regexp.MustCompile(`\\(.)`)
)

func (f *found) readScript(file, content string) error {
	for _, at := range scriptCall.FindAllStringSubmatchIndex(content, -1) {
		switch {
		case at[2] >= 0: // the definition of T
		case at[4] < 0 || at[6] < 0:
			f.problem(file, 1+strings.Count(content[:at[0]], "\n"), "write the text out in T()")
		default:
			f.scripts.add(escaped.ReplaceAllString(content[at[4]+1:at[5]-1], "$1"), file)
		}
	}
	return nil
}
