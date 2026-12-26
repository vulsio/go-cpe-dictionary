package models

import (
	"testing"
	"unicode/utf8"

	"github.com/spf13/viper"
)

func TestConvertToModelsProducesValidUTF8(t *testing.T) {
	viper.Set("threads", 1)

	tests := []struct {
		name  string
		title string
		cpe   string
	}{
		{
			name:  "non-ASCII vendor",
			title: "café product 1.0",
			cpe:   "cpe:2.3:a:caf\xc3\xa9:product:1.0:*:*:*:*:*:*:*",
		},
		{
			name:  "non-ASCII version",
			title: "vendor product 1.0",
			cpe:   "cpe:2.3:a:vendor:product:1.0:\xc3\xa9:*:*:*:*:*:*",
		},
		{
			name:  "non-ASCII other",
			title: "vendor product 1.0",
			cpe:   "cpe:2.3:a:vendor:product:1.0:*:*:*:*:*:*:\xc3\xa9",
		},
		{
			name:  "invalid UTF-8 in title",
			title: "vendor \xc3\\ product 1.0",
			cpe:   "cpe:2.3:a:vendor:product:1.0:*:*:*:*:*:*:*",
		},
	}

	fields := map[string]func(CategorizedCpe) string{
		"Title":           func(c CategorizedCpe) string { return c.Title },
		"CpeURI":          func(c CategorizedCpe) string { return c.CpeURI },
		"CpeFS":           func(c CategorizedCpe) string { return c.CpeFS },
		"Part":            func(c CategorizedCpe) string { return c.Part },
		"Vendor":          func(c CategorizedCpe) string { return c.Vendor },
		"Product":         func(c CategorizedCpe) string { return c.Product },
		"Version":         func(c CategorizedCpe) string { return c.Version },
		"Update":          func(c CategorizedCpe) string { return c.Update },
		"Edition":         func(c CategorizedCpe) string { return c.Edition },
		"Language":        func(c CategorizedCpe) string { return c.Language },
		"SoftwareEdition": func(c CategorizedCpe) string { return c.SoftwareEdition },
		"TargetSoftware":  func(c CategorizedCpe) string { return c.TargetSoftware },
		"TargetHardware":  func(c CategorizedCpe) string { return c.TargetHardware },
		"Other":           func(c CategorizedCpe) string { return c.Other },
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ConvertToModels([]FetchedCPE{{Title: tt.title, CPEs: []string{tt.cpe}}}, NVD, false)
			if len(got) != 1 {
				t.Fatalf("expected 1 CategorizedCpe, got %d", len(got))
			}
			for name, get := range fields {
				if s := get(got[0]); !utf8.ValidString(s) {
					t.Errorf("%s is not valid UTF-8: %x", name, s)
				}
			}
		})
	}
}
