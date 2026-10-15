package main

import "testing"

func find(t *testing.T, slug string) *category {
	t.Helper()
	for _, c := range categories {
		if c.Slug == slug {
			return c
		}
	}
	t.Fatalf("no category %q", slug)
	return nil
}

func TestRun(t *testing.T) {
	tests := []struct {
		category, value, from, to string
		want                      string
	}{
		{"length", "1", "km", "m", "1 kilometer = 1000 meters"},
		{"length", "100", "cm", "m", "100 centimeters = 1 meter"},
		{"length", "1", "mi", "km", "1 mile = 1.609344 kilometers"},
		{"length", "12", "in", "ft", "12 inches = 1 foot"},
		{"length", "1", "m", "ft", "1 meter = 3.2808399 feet"},
		{"length", "1", "mm", "mi", "1 millimeter = 6.2137119e-07 miles"},
		{"weight", "1", "kg", "lb", "1 kilogram = 2.2046226 pounds"},
		{"weight", "16", "oz", "lb", "16 ounces = 1 pound"},
		{"weight", "500", "mg", "g", "500 milligrams = 0.5 grams"},
		{"temperature", "100", "c", "f", "100 degrees Celsius = 212 degrees Fahrenheit"},
		{"temperature", "32", "f", "c", "32 degrees Fahrenheit = 0 degrees Celsius"},
		{"temperature", "0", "c", "k", "0 degrees Celsius = 273.15 kelvins"},
		{"temperature", "300", "k", "c", "300 kelvins = 26.85 degrees Celsius"},
		{"temperature", "-40", "f", "c", "-40 degrees Fahrenheit = -40 degrees Celsius"},
		{"temperature", "-5", "c", "c", "-5 degrees Celsius = -5 degrees Celsius"},
	}
	for _, tc := range tests {
		got, problem := find(t, tc.category).Run(tc.value, tc.from, tc.to)
		if problem != "" || got != tc.want {
			t.Errorf("%s %s %s->%s: got %q (problem %q), want %q",
				tc.category, tc.value, tc.from, tc.to, got, problem, tc.want)
		}
	}
}

func TestRunRejectsBadInput(t *testing.T) {
	tests := []struct {
		category, value, from, to string
	}{
		{"length", "", "m", "ft"},
		{"length", "abc", "m", "ft"},
		{"length", "1,5", "m", "ft"},
		{"length", "NaN", "m", "ft"},
		{"length", "Inf", "m", "ft"},
		{"length", "0x10", "m", "ft"},
		{"length", "1e999", "m", "ft"},
		{"length", "-3", "m", "ft"},
		{"length", "1", "m", "parsec"},
		{"weight", "-1", "kg", "lb"},
		{"weight", "1e308", "kg", "mg"},
		{"temperature", "-300", "c", "f"},
		{"temperature", "-500", "f", "c"},
		{"temperature", "-1", "k", "c"},
	}
	for _, tc := range tests {
		got, problem := find(t, tc.category).Run(tc.value, tc.from, tc.to)
		if problem == "" || got != "" {
			t.Errorf("%s %q %s->%s: expected a problem, got result %q", tc.category, tc.value, tc.from, tc.to, got)
		}
	}
}

func TestFormat(t *testing.T) {
	tests := map[float64]string{
		0:                  "0",
		1000:               "1000",
		0.5:                "0.5",
		1.0000000000000002: "1",
		12345678.9:         "12345679",
		2e15:               "2e+15",
	}
	for in, want := range tests {
		if got := format(in); got != want {
			t.Errorf("format(%v) = %q, want %q", in, got, want)
		}
	}
}
