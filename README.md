# trackingcard

A small Go library that renders shipment tracking events as a PNG "card"
image — a timeline of dates/details styled like a typical package-tracking
UI — with an optional diagonal brand watermark. No HTTP server, no browser,
no external services: just events in, PNG bytes out.

## Install

```bash
go get github.com/chekun/trackingcard
```

## Usage

```go
package main

import (
	"os"

	"github.com/chekun/trackingcard"
)

func main() {
	events := []trackingcard.Event{
		{Date: "2026-08-09 16:10", Details: "Ready for customer collection at pitstop"},
		{Date: "2026-08-08 15:15", Details: "Parcel received by Relay"},
		{Date: "2026-08-07 17:55", Details: "Handover to local carrier"},
		// ...
	}

	png, err := trackingcard.RenderPNG(events, trackingcard.Options{
		TrackingNumber: "trackingnumber",
		Brand:          "MyBrand", // diagonal watermark; omit for none
	})
	if err != nil {
		panic(err)
	}
	os.WriteFile("card.png", png, 0644)
}
```

Or write straight to a file:

```go
err := trackingcard.RenderToFile(events, opts, "card.png")
```

### Event

```go
type Event struct {
	Date              string `json:"Date"`              // "2006-01-02 15:04"
	StatusDescription string `json:"StatusDescription"` // optional, prefixed onto Details when set
	Details           string `json:"Details"`
}
```

Events don't need to be pre-sorted — they're always sorted newest-first
before rendering.

### Options

| Field            | Default                       | Notes                                                                 |
|------------------|--------------------------------|------------------------------------------------------------------------|
| `TrackingNumber` | —                              | Shown top-right of the header. Omit to hide it.                       |
| `Status`         | latest event's `Details`       | Headline shown under the header.                                      |
| `Brand`          | —                               | Text tiled diagonally as a watermark. Omit for no watermark.          |
| `Watermark`      | `DefaultWatermarkOptions()`     | Opacity/size/angle/spacing/color for the watermark; see below.        |
| `SourceLocation` | `trackingcard.BeijingLocation`  | Timezone `Event.Date` values are in. Display is always converted to UTC. |
| `MaxEvents`      | `DefaultMaxEvents` (5)          | Cap on most-recent events shown. Negative shows all.                  |

### Watermark

```go
type WatermarkOptions struct {
	Opacity  float64    // 0..1, default 0.08
	FontSize float64    // points, default 20
	Angle    float64    // degrees, default -30
	SpacingX float64    // default 220
	SpacingY float64    // default 140
	Color    color.Color // default black
}
```

Leave `Options.Watermark` as the zero value to use the defaults above —
it's an all-or-nothing swap, not a field-by-field merge, so set every
field if you customize it.

### Timezones

`Event.Date` is parsed in `Options.SourceLocation` (Beijing Time / UTC+8 by
default) and always **displayed in UTC**. Pass a different location to
override, e.g.:

```go
opts.SourceLocation = time.FixedZone("EST", -5*3600)
```

## CLI (for local preview)

```bash
go run ./cmd/trackingcard -in sample.json -out card.png \
  -num "trackingnumber" -brand "MyBrand" -max 5
```

| Flag       | Default | Meaning                                              |
|------------|---------|-------------------------------------------------------|
| `-in`      | `-`     | JSON events file, or `-` for stdin                    |
| `-out`     | `card.png` | Output PNG path                                    |
| `-num`     | —       | Tracking number for the header                        |
| `-status`  | —       | Headline text (defaults to latest event's `Details`)  |
| `-brand`   | —       | Watermark text                                         |
| `-max`     | 5       | Max events shown (negative = all)                      |

`sample.json` in this repo is example input data for trying the CLI.

## Project layout

```
types.go             Event, Options, WatermarkOptions
render.go            Card layout + rendering (RenderPNG, RenderToFile)
watermark.go          Diagonal watermark tiling
cmd/trackingcard/     CLI wrapper around the library, for local preview
sample.json           Example event data
```

## Requirements

Go 1.25+. Fonts are the Go-bundled `gofont` faces
(`golang.org/x/image/font/gofont`), so there's no external font file or
system font dependency.
