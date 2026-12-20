package locale

import "testing"

func TestMatch(t *testing.T) {
	for header, want := range map[string]string{
		"":                                    "en",
		"en-US,en;q=0.9":                      "en",
		"de-AT,de;q=0.9,en;q=0.8":             "de",
		"pt-BR,pt;q=0.9":                      "pt",
		"pt-PT":                               "pt",
		"zh-CN,zh;q=0.9":                      "zh",
		"zh-TW,zh;q=0.9,en-US;q=0.8":          "zh-TW",
		"zh-HK":                               "zh-TW",
		"zh-Hant-TW":                          "zh-TW",
		"zh-Hans-SG":                          "zh",
		"es-419,es;q=0.9":                     "es",
		"cs-CZ,cs;q=0.9":                      "en",
		"cs-CZ,cs;q=0.9,pl;q=0.8,en;q=0.7":    "pl",
		"en;q=0.5,fr":                         "fr",
		"not a header, at all;q=many":         "en",
		"uk-UA,uk;q=0.9,ru;q=0.8,en-US;q=0.7": "uk",
	} {
		if got := Match(header); got != want {
			t.Errorf("%q: got %s, want %s", header, got, want)
		}
	}
}

func TestByCode(t *testing.T) {
	for code, want := range map[string]string{"pl": "Polski", "en": "English", "": "English", "../x": "English"} {
		if got := ByCode(code).Name; got != want {
			t.Errorf("%q: got %s, want %s", code, got, want)
		}
	}
}

func TestCountry(t *testing.T) {
	for _, c := range []struct{ code, country, want string }{
		{"en", "DE", "Germany"}, {"de", "de", "Deutschland"}, {"ja", "DE", "ドイツ"}, {"zh-TW", "DE", "德國"},
		{"pl", "XK", "Kosowo"}, {"en", "XX", ""}, {"en", "", ""},
	} {
		if got := Country(c.code, c.country); got != c.want {
			t.Errorf("%s in %s: got %q, want %q", c.country, c.code, got, c.want)
		}
	}
}
