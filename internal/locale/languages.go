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
	// Font is a Google font for languages with letters that Rubik, the website's font, doesn't have.
	// Their letters are taller too, so pages give them more room.
	Font string
}

// Default is the language that all texts are written in.
const Default = "en"

// Languages are those that the website can be shown in, in the order in which people choose from them:
// by how many active players come from countries that speak them. The default comes first.
var Languages = []Language{
	{Default, "English", "gb", ""},
	{"ru", "Русский", "ru", ""},
	{"pl", "Polski", "pl", ""},
	{"de", "Deutsch", "de", ""},
	{"es", "Español", "es", ""},
	{"pt", "Português (Brasil)", "br", ""},
	{"fr", "Français", "fr", ""},
	{"vi", "Tiếng Việt", "vn", "Be Vietnam Pro"},
	{"ja", "日本語", "jp", "Noto Sans JP"},
	{"uk", "Українська", "ua", ""},
	{"id", "Bahasa Indonesia", "id", ""},
	{"zh-TW", "繁體中文", "tw", "Noto Sans TC"},
	{"zh", "简体中文", "cn", "Noto Sans SC"},
	{"nl", "Nederlands", "nl", ""},
	{"ms", "Bahasa Melayu", "my", ""},
	{"th", "ไทย", "th", "Noto Sans Thai"},
	{"tr", "Türkçe", "tr", ""},
	{"fi", "Suomi", "fi", ""},
	{"it", "Italiano", "it", ""},
	{"hu", "Magyar", "hu", ""},
	{"ro", "Română", "ro", ""},
	{"ko", "한국어", "kr", "Noto Sans KR"},
	{"sv", "Svenska", "se", ""},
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
