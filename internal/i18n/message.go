package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

//go:embed locales/*.json
var locales embed.FS

// localizers reads the embedded texts on the first use. They never change
// after that.
var localizers = sync.OnceValue(loadLocalizers)

// loadLocalizers panics when a file cannot be read, because the files are part
// of the program: a broken one is a mistake in the code, and any test finds it.
func loadLocalizers() map[Language]*i18n.Localizer {
	bundle := i18n.NewBundle(language.English)
	bundle.RegisterUnmarshalFunc("json", json.Unmarshal)
	loaded := map[Language]*i18n.Localizer{}
	for _, lang := range []Language{English, BrazilianPortuguese} {
		path := fmt.Sprintf("locales/%s.json", lang)
		if _, err := bundle.LoadMessageFileFS(locales, path); err != nil {
			panic(fmt.Sprintf("load texts of %s: %v", lang, err))
		}
		loaded[lang] = i18n.NewLocalizer(bundle, string(lang))
	}
	return loaded
}

// Message returns the text id in lang, with data in the fields of its
// template. A text that does not exist gives the id itself, so the mistake
// shows on the screen and in the tests instead of leaving a blank.
func Message(lang Language, id string, data map[string]any) string {
	localizer, ok := localizers()[lang]
	if !ok {
		localizer = localizers()[English]
	}
	text, err := localizer.Localize(&i18n.LocalizeConfig{MessageID: id, TemplateData: data})
	if err != nil {
		return id
	}
	return text
}
