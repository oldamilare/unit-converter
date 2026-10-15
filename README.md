# Unit Converter

A small web app that converts between units of length, weight and temperature. Written in Go using only the standard library, with no database and no packages to install.

Project page: https://roadmap.sh/projects/unit-converter

## What it does

There's a page for each kind of unit:

| Page | Units |
| --- | --- |
| `/length` | millimeter, centimeter, meter, kilometer, inch, foot, yard, mile |
| `/weight` | milligram, gram, kilogram, ounce, pound |
| `/temperature` | Celsius, Fahrenheit, Kelvin |

Enter a value, pick the units to convert from and to, and press Convert. The form posts back to the same page, the server does the maths, and the page reloads with the answer (for example `5 miles = 8.04672 kilometers`). Your value and units stay filled in so you can tweak and convert again.

## Run it

You need Go 1.21 or newer (`brew install go` on a Mac).

```bash
go run .
```

Then open http://localhost:8080. To use another port:

```bash
go run . -addr :3000
```

To build a single binary (the HTML and CSS are embedded in it):

```bash
go build
./unit-converter
```

## Tests

```bash
go test ./...
```

The tests cover the conversions in every category, number formatting, and the inputs that should be rejected.

## How it's laid out

- `main.go`: the web server and page handlers
- `convert.go`: the units, the conversion maths, and input validation
- `convert_test.go`: tests
- `templates/page.html`: the one HTML template all three pages share
- `static/style.css`: styling

Length and weight convert through a base unit (metre, gram). Temperature converts through Celsius.

## Input handling

The server checks everything again even though the browser already does some checking. It rejects an empty or non-numeric value, negative lengths and weights, temperatures below absolute zero, unknown units, and results too large to show. Results are rounded to about 8 significant digits.
