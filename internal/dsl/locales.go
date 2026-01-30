package dsl

import (
	"fmt"
	"sort"
	"strings"
)

// MonthLocales maps locale names to their month replacements.
// Each locale provides mappings from localized month names to English month names.
var MonthLocales = map[string][]Replacement{
	"dutch": {
		{Old: "januari", New: "January"},
		{Old: "februari", New: "February"},
		{Old: "maart", New: "March"},
		{Old: "april", New: "April"},
		{Old: "mei", New: "May"},
		{Old: "juni", New: "June"},
		{Old: "juli", New: "July"},
		{Old: "augustus", New: "August"},
		{Old: "september", New: "September"},
		{Old: "oktober", New: "October"},
		{Old: "november", New: "November"},
		{Old: "december", New: "December"},
	},
}

// GetLocaleReplacements returns the month replacements for the given locale name.
// Returns an error if the locale is unknown.
func GetLocaleReplacements(locale string) ([]Replacement, error) {
	replacements, ok := MonthLocales[locale]
	if !ok {
		available := availableLocales()
		return nil, fmt.Errorf("unknown locale: :%s (available: %s)", locale, strings.Join(available, ", "))
	}

	return replacements, nil
}

// availableLocales returns a sorted list of available locale names.
func availableLocales() []string {
	locales := make([]string, 0, len(MonthLocales))
	for name := range MonthLocales {
		locales = append(locales, name)
	}

	sort.Strings(locales)

	return locales
}
