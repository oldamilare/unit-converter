package main

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

type unit struct {
	Key      string
	Label    string
	singular string
	plural   string
	symbol   string
	factor   float64 // size of one of this unit in the category's base unit
}

type category struct {
	Slug    string
	Title   string
	Units   []unit
	check   func(value float64, from unit) error
	convert func(value float64, from, to unit) float64
}

func newUnit(key, singular, plural, symbol string, factor float64) unit {
	label := strings.ToUpper(plural[:1]) + plural[1:] + " (" + symbol + ")"
	return unit{key, label, singular, plural, symbol, factor}
}

var categories = []*category{
	{
		Slug:  "length",
		Title: "Length",
		Units: []unit{ // base unit: metre
			newUnit("mm", "millimeter", "millimeters", "mm", 0.001),
			newUnit("cm", "centimeter", "centimeters", "cm", 0.01),
			newUnit("m", "meter", "meters", "m", 1),
			newUnit("km", "kilometer", "kilometers", "km", 1000),
			newUnit("in", "inch", "inches", "in", 0.0254),
			newUnit("ft", "foot", "feet", "ft", 0.3048),
			newUnit("yd", "yard", "yards", "yd", 0.9144),
			newUnit("mi", "mile", "miles", "mi", 1609.344),
		},
		check:   notNegative("length"),
		convert: byFactor,
	},
	{
		Slug:  "weight",
		Title: "Weight",
		Units: []unit{ // base unit: gram
			newUnit("mg", "milligram", "milligrams", "mg", 0.001),
			newUnit("g", "gram", "grams", "g", 1),
			newUnit("kg", "kilogram", "kilograms", "kg", 1000),
			newUnit("oz", "ounce", "ounces", "oz", 28.349523125),
			newUnit("lb", "pound", "pounds", "lb", 453.59237),
		},
		check:   notNegative("weight"),
		convert: byFactor,
	},
	{
		Slug:  "temperature",
		Title: "Temperature",
		Units: []unit{
			newUnit("c", "degree Celsius", "degrees Celsius", "°C", 0),
			newUnit("f", "degree Fahrenheit", "degrees Fahrenheit", "°F", 0),
			newUnit("k", "kelvin", "kelvins", "K", 0),
		},
		check:   aboveAbsoluteZero,
		convert: temperature,
	},
}

func byFactor(value float64, from, to unit) float64 {
	return value * from.factor / to.factor
}

func notNegative(what string) func(float64, unit) error {
	return func(value float64, _ unit) error {
		if value < 0 {
			return fmt.Errorf("%s can't be negative.", strings.ToUpper(what[:1])+what[1:])
		}
		return nil
	}
}

func aboveAbsoluteZero(value float64, from unit) error {
	floor := map[string]float64{"c": -273.15, "f": -459.67, "k": 0}[from.Key]
	if value < floor {
		return fmt.Errorf("That's below absolute zero (%s %s).", format(floor), from.symbol)
	}
	return nil
}

func temperature(value float64, from, to unit) float64 {
	var c float64
	switch from.Key {
	case "f":
		c = (value - 32) * 5 / 9
	case "k":
		c = value - 273.15
	default:
		c = value
	}
	switch to.Key {
	case "f":
		return c*9/5 + 32
	case "k":
		return c + 273.15
	}
	return c
}

func (c *category) unit(key string) (unit, bool) {
	for _, u := range c.Units {
		if u.Key == key {
			return u, true
		}
	}
	return unit{}, false
}

var numberPattern = regexp.MustCompile(`^[+-]?(\d+\.?\d*|\.\d+)([eE][+-]?\d+)?$`)

// Run takes the raw form input and returns either a sentence with the
// result or a message explaining what was wrong.
func (c *category) Run(raw, fromKey, toKey string) (result, problem string) {
	if raw == "" {
		return "", "Enter a value to convert."
	}
	value, err := strconv.ParseFloat(raw, 64)
	if !numberPattern.MatchString(raw) || err != nil || math.IsInf(value, 0) {
		return "", "That doesn't look like a number. Try something like 12.5."
	}
	from, okFrom := c.unit(fromKey)
	to, okTo := c.unit(toKey)
	if !okFrom || !okTo {
		return "", "Pick a unit to convert from and a unit to convert to."
	}
	if err := c.check(value, from); err != nil {
		return "", err.Error()
	}

	converted := c.convert(value, from, to)
	if math.IsInf(converted, 0) || math.IsNaN(converted) {
		return "", "That result is too large to show."
	}
	shownValue, shownResult := format(value), format(converted)
	return fmt.Sprintf("%s %s = %s %s",
		shownValue, name(from, shownValue), shownResult, name(to, shownResult)), ""
}

// name picks singular or plural from the text that's actually shown,
// so 1.0000000000000002 still reads as "1 foot".
func name(u unit, shown string) string {
	if shown == "1" {
		return u.singular
	}
	return u.plural
}

// format rounds to about 8 significant digits so results like
// 3.2808398950131235 or 26.850000000000023 read cleanly.
func format(v float64) string {
	if v == 0 {
		return "0"
	}
	abs := math.Abs(v)
	if abs < 1e-6 || abs >= 1e15 {
		return strconv.FormatFloat(v, 'g', 8, 64)
	}
	decimals := 7 - int(math.Floor(math.Log10(abs)))
	if decimals < 0 {
		decimals = 0
	}
	s := strconv.FormatFloat(v, 'f', decimals, 64)
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	return s
}
