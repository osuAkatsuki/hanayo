package locale

import "golang.org/x/text/language"

// Language is one that the website can be shown in.
type Language struct {
	// Code names the language's file in translations/, and is what the "language" cookie holds.
	Code string
	// Name is what people who speak it call it.
	Name string
	// Country is the one whose flag stands for it.
	Country string
}

// Default is the language that all texts are written in.
const Default = "en"

// Languages are those that the website can be shown in, in the order in which people choose from them:
// by how many active players come from countries that speak them. The default comes first.
var Languages = []Language{
	{Default, "English", "gb"},
	{"ru", "Русский", "ru"},
	{"pl", "Polski", "pl"},
	{"de", "Deutsch", "de"},
	{"es", "Español", "es"},
	{"pt", "Português (Brasil)", "br"},
	{"fr", "Français", "fr"},
	{"vi", "Tiếng Việt", "vn"},
	{"ja", "日本語", "jp"},
	{"uk", "Українська", "ua"},
	{"id", "Bahasa Indonesia", "id"},
	{"zh-TW", "繁體中文", "tw"},
	{"zh", "简体中文", "cn"},
	{"nl", "Nederlands", "nl"},
	{"ms", "Bahasa Melayu", "my"},
	{"th", "ไทย", "th"},
	{"tr", "Türkçe", "tr"},
	{"fi", "Suomi", "fi"},
	{"it", "Italiano", "it"},
	{"hu", "Magyar", "hu"},
	{"ro", "Română", "ro"},
	{"ko", "한국어", "kr"},
	{"sv", "Svenska", "se"},
}

// ByCode returns the language with code, or the default one.
func ByCode(code string) Language {
	for _, l := range Languages {
		if l.Code == code {
			return l
		}
	}
	return Languages[0]
}

var matcher = language.NewMatcher(tags())

func tags() []language.Tag {
	tags := make([]language.Tag, len(Languages))
	for i, l := range Languages {
		tags[i] = language.MustParse(l.Code)
	}
	return tags
}

// Match returns the code of the language that fits an Accept-Language header best.
func Match(acceptLanguage string) string {
	wanted, _, err := language.ParseAcceptLanguage(acceptLanguage)
	if err != nil {
		return Default
	}
	_, i, confidence := matcher.Match(wanted...)
	if confidence < language.High {
		return Default
	}
	return Languages[i].Code
}
