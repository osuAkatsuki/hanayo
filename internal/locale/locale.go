// Package locale has the website's texts in other languages. scripts/translations writes them.
package locale

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"

	"golang.org/x/text/language"
	"golang.org/x/text/language/display"
)

// Catalog is a language's file in translations/. Its keys are the English texts.
type Catalog struct {
	// Scripts are the texts of the JavaScript, which gets them with each page.
	Scripts map[string]string `json:"scripts"`
	// Pages are those that only the templates and the Go code use.
	Pages map[string]string `json:"pages"`
	// Medals are the names and descriptions of medals, which only profiles show.
	Medals map[string]string `json:"medals"`
}

//go:embed translations/*.json
var files embed.FS

var catalogs = load()

func load() map[string]Catalog {
	loaded := make(map[string]Catalog, len(Languages))
	for _, l := range Languages {
		if l.Code == Default {
			continue
		}
		data, err := files.ReadFile("translations/" + l.Code + ".json")
		if errors.Is(err, fs.ErrNotExist) {
			continue // It was just added to Languages, and scripts/translations writes its file next.
		}
		if err != nil {
			panic(err)
		}
		var c Catalog
		if err := json.Unmarshal(data, &c); err != nil {
			panic(fmt.Errorf("translations/%s.json: %w", l.Code, err))
		}
		loaded[l.Code] = c
	}
	return loaded
}

// Get returns text in the language with code, or as it is when there is no translation.
func Get(code, text string, vars ...interface{}) string {
	catalog := catalogs[code]
	if translated := catalog.Pages[text]; translated != "" {
		text = translated
	} else if translated := catalog.Scripts[text]; translated != "" {
		text = translated
	}
	if len(vars) > 0 {
		return fmt.Sprintf(text, vars...)
	}
	return text
}

// Scripts returns the texts of the JavaScript in the language with code.
func Scripts(code string) map[string]string {
	return catalogs[code].Scripts
}

// Medals returns the names and descriptions of medals in the language with code.
func Medals(code string) map[string]string {
	return catalogs[code].Medals
}

// Country returns what the country with the given ISO code is called in the language with code, or "" if
// it isn't known.
func Country(code, country string) string {
	region, err := language.ParseRegion(country)
	if err != nil || !region.IsCountry() {
		return ""
	}
	return display.Regions(language.Make(code)).Name(region)
}
