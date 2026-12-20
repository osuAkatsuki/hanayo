package main

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

var (
	verb     = regexp.MustCompile(`%(?:\[(\d+)\])?([sdv])`)
	variable = regexp.MustCompile(`{{-? \w+ }}`)
	tag      = regexp.MustCompile(`<[^>]*>`)
)

// check returns an error if translated can't take the place of text.
func check(text, translated string) error {
	if strings.TrimSpace(translated) == "" {
		return errors.New("it's empty")
	}
	for _, part := range []struct {
		name string
		find func(string) []string
	}{
		{"placeholders", verbs},
		{"placeholders", func(s string) []string { return variable.FindAllString(s, -1) }},
		{"tags", func(s string) []string { return tag.FindAllString(s, -1) }},
	} {
		want, got := part.find(text), part.find(translated)
		sort.Strings(want)
		sort.Strings(got)
		if strings.Join(want, "") != strings.Join(got, "") {
			return fmt.Errorf("the %s should be %q, but are %q", part.name, want, got)
		}
	}
	return nil
}

// verbs returns the Printf verbs of s with the number of the value that each one shows.
func verbs(s string) []string {
	var found []string
	next := 1
	for _, v := range verb.FindAllStringSubmatch(s, -1) {
		if v[1] != "" {
			fmt.Sscan(v[1], &next)
		}
		found = append(found, fmt.Sprintf("%%[%d]%s", next, v[2]))
		next++
	}
	return found
}
