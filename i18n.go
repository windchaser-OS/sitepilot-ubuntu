package main

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

//go:embed locales/*.json
var translations embed.FS

var languages = []string{"zh", "en", "es", "fr", "de", "pt", "ru", "ja", "ko", "ar"}

type locale string

const defaultLocale locale = "zh"
const languageHeader = "X-SitePilot-Language"

var catalogs = loadCatalogs()

func loadCatalogs() map[locale]map[string]string {
	out := make(map[locale]map[string]string)
	for _, code := range languages {
		raw, err := translations.ReadFile("locales/" + code + ".json")
		if err != nil {
			panic(err)
		}
		var labels map[string]string
		if err = json.Unmarshal(raw, &labels); err != nil {
			panic(err)
		}
		out[locale(code)] = labels
	}
	return out
}

// Language is selected per HTTP request, never by mutating server state.
func (l locale) text(key string, values ...any) string {
	message := catalogs[l][key]
	if message == "" {
		message = catalogs[defaultLocale][key]
	}
	if message == "" {
		return key
	}
	if len(values) == 0 {
		return message
	}
	pairs := make([]string, 0, 2*len(values))
	for i, v := range values {
		pairs = append(pairs, "{"+strconv.Itoa(i)+"}", fmt.Sprint(v))
	}
	return strings.NewReplacer(pairs...).Replace(message)
}

type localizedError struct {
	key    string
	values []any
}

func problem(key string, values ...any) error {
	return &localizedError{key, values}
}
func (err *localizedError) Error() string {
	return defaultLocale.text(err.key, err.values...)
}
func (l locale) describe(err error) string {
	var issue *localizedError
	if errors.As(err, &issue) {
		return l.text(issue.key, issue.values...)
	}
	return err.Error()
}

func browserCatalog() []byte {
	data, err := json.Marshal(catalogs)
	if err != nil {
		panic(err)
	}
	return append([]byte("const sitepilotLocales="), append(data, ';')...)
}
