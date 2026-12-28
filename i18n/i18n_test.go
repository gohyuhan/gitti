package i18n

import (
	"reflect"
	"regexp"
	"slices"
	"testing"
)

var (
	placeholder = regexp.MustCompile(`%(\[\d+\])?[a-z]|\{[a-z/-]+\}`)
	leadingKey  = regexp.MustCompile(`^\[[^\]]+\]`)
)

// Every language has every text, with the keys and placeholders of English. A list has as many lines as
// in English, except AboutGitti, whose sentences break where they fit.
func TestEveryLanguageHasEveryText(t *testing.T) {
	english := reflect.ValueOf(eN)
	for code, language := range map[string]LanguageMapping{"JA": jA, "ZH-HANT": zH_HANT, "ZH-HANS": zH_HANS} {
		translated := reflect.ValueOf(language)
		for i := range english.NumField() {
			if english.Type().Field(i).Name == "AboutGitti" {
				if translated.Field(i).Len() == 0 {
					t.Errorf("%s has no AboutGitti", code)
				}
				continue
			}
			compareTexts(t, code+" "+english.Type().Field(i).Name, english.Field(i), translated.Field(i))
		}
	}
}

func compareTexts(t *testing.T, name string, english reflect.Value, translated reflect.Value) {
	t.Helper()
	switch english.Kind() {
	case reflect.String:
		if (english.String() == "") != (translated.String() == "") {
			t.Errorf("%s is %q, in English %q", name, translated, english)
		}
		wantSame(t, name, placeholder, english, translated)
	case reflect.Slice:
		if english.Len() != translated.Len() {
			t.Errorf("%s has %d lines, in English %d", name, translated.Len(), english.Len())
			return
		}
		for i := range english.Len() {
			if english.Index(i).Kind() == reflect.String {
				wantSame(t, name, leadingKey, english.Index(i), translated.Index(i))
			}
			compareTexts(t, name, english.Index(i), translated.Index(i))
		}
	case reflect.Struct:
		for i := range english.NumField() {
			compareTexts(t, name, english.Field(i), translated.Field(i))
		}
	case reflect.Map:
		if english.Len() != translated.Len() {
			t.Errorf("%s has %d entries, in English %d", name, translated.Len(), english.Len())
		}
		for _, key := range english.MapKeys() {
			if entry := translated.MapIndex(key); entry.IsValid() {
				compareTexts(t, name+" "+key.String(), english.MapIndex(key), entry)
			} else {
				t.Errorf("%s has no %s", name, key)
			}
		}
	default:
		t.Fatalf("%s has the unexpected type %s", name, english.Type())
	}
}

func wantSame(t *testing.T, name string, part *regexp.Regexp, english reflect.Value, translated reflect.Value) {
	t.Helper()
	got, want := part.FindAllString(translated.String(), -1), part.FindAllString(english.String(), -1)
	if !slices.Equal(got, want) {
		t.Errorf("%s has %q, in English %q", name, got, want)
	}
}
