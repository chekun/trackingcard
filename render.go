package trackingcard

import (
	"bytes"
	"fmt"
	"image/color"
	"sort"
	"strings"
	"time"

	"github.com/fogleman/gg"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
)

const (
	cardWidth  = 840
	padding    = 28
	dotRadius  = 5
	lineHeight = 20
	rowGap     = 14
	timelineX  = padding + 10
	textStartX = padding + 34
	dateFontPx = 13
	textFontPx = 14
	headingPx  = 22

	dateLayout = "2006-01-02 15:04"
)

var (
	colorBg       = color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}
	colorBorder   = color.RGBA{0xE4, 0xE4, 0xE7, 0xFF} // zinc-200
	colorHeading  = color.RGBA{0x18, 0x18, 0x1B, 0xFF} // zinc-900
	colorSubtle   = color.RGBA{0x71, 0x71, 0x7A, 0xFF} // zinc-500
	colorText     = color.RGBA{0x27, 0x27, 0x2A, 0xFF} // zinc-800
	colorLine     = color.RGBA{0xE4, 0xE4, 0xE7, 0xFF}
	colorAccent   = color.RGBA{0x25, 0x63, 0xEB, 0xFF} // blue-600
	colorAccentBg = color.RGBA{0xDB, 0xEA, 0xFE, 0xFF} // blue-100
	colorDotFill  = color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}
	colorDotEdge  = color.RGBA{0xD4, 0xD4, 0xD8, 0xFF} // zinc-300
)

// RenderPNG lays out events into a tracking card and returns the encoded PNG bytes.
func RenderPNG(events []Event, opts Options) ([]byte, error) {
	dc, err := render(events, opts)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := dc.EncodePNG(&buf); err != nil {
		return nil, fmt.Errorf("encoding PNG: %w", err)
	}
	return buf.Bytes(), nil
}

// RenderToFile is a convenience wrapper that writes the card PNG to path.
func RenderToFile(events []Event, opts Options, path string) error {
	dc, err := render(events, opts)
	if err != nil {
		return err
	}
	if err := dc.SavePNG(path); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	return nil
}

func render(events []Event, opts Options) (*gg.Context, error) {
	if len(events) == 0 {
		return nil, fmt.Errorf("trackingcard: no events given")
	}

	loc := opts.SourceLocation
	if loc == nil {
		loc = BeijingLocation
	}

	events = sortedNewestFirst(events, loc)

	maxEvents := opts.MaxEvents
	if maxEvents == 0 {
		maxEvents = DefaultMaxEvents
	}
	if maxEvents >= 0 && len(events) > maxEvents {
		events = events[:maxEvents]
	}

	headline := opts.Status
	if headline == "" {
		headline = events[0].Details
	}

	regularFace, err := loadFace(goregular.TTF, textFontPx)
	if err != nil {
		return nil, err
	}
	boldFace, err := loadFace(gobold.TTF, headingPx)
	if err != nil {
		return nil, err
	}
	dateFace, err := loadFace(goregular.TTF, dateFontPx)
	if err != nil {
		return nil, err
	}
	headlineFace, err := loadFace(gobold.TTF, 16)
	if err != nil {
		return nil, err
	}
	smallFace, err := loadFace(goregular.TTF, 12)
	if err != nil {
		return nil, err
	}

	// Measure pass: lay out wrapped text using a scratch context at the final width.
	measure := gg.NewContext(cardWidth, 100)
	measure.SetFontFace(regularFace)

	textWidth := float64(cardWidth) - float64(textStartX) - float64(padding)

	rows := make([]rowLayout, 0, len(events))
	for _, ev := range events {
		details := ev.Details
		if ev.StatusDescription != "" {
			details = ev.StatusDescription + " — " + details
		}
		lines := wrapText(measure, details, textWidth)
		if len(lines) == 0 {
			lines = []string{""}
		}
		h := float64(len(lines)) * lineHeight
		rows = append(rows, rowLayout{event: ev, lines: lines, dateStr: toUTCDisplay(ev.Date, loc), height: h})
	}

	headerTop := float64(padding)
	headerHeight := 34.0
	if opts.TrackingNumber != "" {
		headerHeight += 20
	}
	statusHeight := 30.0
	timelineTop := headerTop + headerHeight + statusHeight

	contentHeight := 0.0
	for _, r := range rows {
		contentHeight += r.height + rowGap
	}
	footerHeight := 34.0

	totalHeight := timelineTop + contentHeight + footerHeight + float64(padding)

	dc := gg.NewContext(cardWidth, int(totalHeight))
	dc.SetColor(colorBg)
	dc.Clear()

	// Card border.
	dc.SetColor(colorBorder)
	dc.SetLineWidth(1)
	dc.DrawRoundedRectangle(0.5, 0.5, float64(cardWidth)-1, totalHeight-1, 12)
	dc.Stroke()

	// Header.
	dc.SetFontFace(boldFace)
	dc.SetColor(colorHeading)
	dc.DrawString("Tracking Information", padding, headerTop+headingPx-4)

	if opts.TrackingNumber != "" {
		dc.SetFontFace(dateFace)
		dc.SetColor(colorSubtle)
		w, _ := dc.MeasureString(opts.TrackingNumber)
		dc.DrawString(opts.TrackingNumber, float64(cardWidth)-float64(padding)-w, headerTop+headingPx-4+20)
	}

	// Divider under header.
	dividerY := headerTop + headerHeight
	dc.SetColor(colorLine)
	dc.SetLineWidth(1)
	dc.DrawLine(float64(padding), dividerY, float64(cardWidth)-float64(padding), dividerY)
	dc.Stroke()

	// Status headline.
	dc.SetFontFace(headlineFace)
	dc.SetColor(colorAccent)
	dc.DrawString(headline, padding, dividerY+22)

	// Timeline rows.
	centers := make([]float64, len(rows))
	y := timelineTop
	for i, r := range rows {
		centers[i] = y + lineHeight/2
		y += r.height + rowGap
	}

	// Connector line behind the dots.
	if len(centers) > 1 {
		dc.SetColor(colorLine)
		dc.SetLineWidth(1.5)
		dc.DrawLine(float64(timelineX), centers[0], float64(timelineX), centers[len(centers)-1])
		dc.Stroke()
	}

	y = timelineTop
	for i, r := range rows {
		rowTop := y
		center := centers[i]

		if i == 0 {
			dc.SetColor(colorAccentBg)
			dc.DrawCircle(float64(timelineX), center, dotRadius+3)
			dc.Fill()
			dc.SetColor(colorAccent)
			dc.DrawCircle(float64(timelineX), center, dotRadius)
			dc.Fill()
		} else {
			dc.SetColor(colorDotFill)
			dc.DrawCircle(float64(timelineX), center, dotRadius)
			dc.FillPreserve()
			dc.SetColor(colorDotEdge)
			dc.SetLineWidth(1.5)
			dc.Stroke()
		}

		dc.SetFontFace(dateFace)
		dc.SetColor(colorSubtle)
		dc.DrawString(r.dateStr, float64(textStartX), rowTop+lineHeight-6)

		dateW, _ := dc.MeasureString(r.dateStr)
		detailsX := float64(textStartX) + dateW + 10
		dc.SetFontFace(regularFace)
		if i == 0 {
			dc.SetColor(colorHeading)
		} else {
			dc.SetColor(colorText)
		}
		for li, line := range r.lines {
			ly := rowTop + float64(li)*lineHeight + lineHeight - 6
			lx := detailsX
			if li > 0 {
				lx = float64(textStartX)
			}
			dc.DrawString(line, lx, ly)
		}

		y += r.height + rowGap
	}

	// Footer.
	dc.SetFontFace(smallFace)
	dc.SetColor(colorSubtle)
	footerNote := fmt.Sprintf(
		"All times shown in UTC · Generated %s",
		time.Now().UTC().Format(dateLayout)+" UTC",
	)
	dc.DrawString(footerNote, float64(padding), totalHeight-float64(padding)+4)

	if opts.Brand != "" {
		if err := applyWatermark(dc, opts.Brand, opts.Watermark.withDefaults()); err != nil {
			return nil, err
		}
	}

	return dc, nil
}

type rowLayout struct {
	event   Event
	lines   []string
	dateStr string
	height  float64
}

func sortedNewestFirst(events []Event, loc *time.Location) []Event {
	out := make([]Event, len(events))
	copy(out, events)
	sort.SliceStable(out, func(i, j int) bool {
		ti, erri := time.ParseInLocation(dateLayout, out[i].Date, loc)
		tj, errj := time.ParseInLocation(dateLayout, out[j].Date, loc)
		if erri != nil || errj != nil {
			return false // leave original order if unparsable
		}
		return ti.After(tj)
	})
	return out
}

// toUTCDisplay parses dateStr as a time in loc and reformats it in UTC,
// using the same "YYYY-MM-DD HH:MM" layout. If dateStr doesn't parse, it's
// returned unchanged so a single malformed entry doesn't break rendering.
func toUTCDisplay(dateStr string, loc *time.Location) string {
	t, err := time.ParseInLocation(dateLayout, dateStr, loc)
	if err != nil {
		return dateStr
	}
	return t.UTC().Format(dateLayout)
}

// zoneOffsetLabel renders loc's fixed offset as e.g. "UTC+8" or "UTC-5".
func zoneOffsetLabel(loc *time.Location) string {
	_, offsetSec := time.Now().In(loc).Zone()
	hours := offsetSec / 3600
	if hours >= 0 {
		return fmt.Sprintf("UTC+%d", hours)
	}
	return fmt.Sprintf("UTC%d", hours)
}

func loadFace(ttf []byte, points float64) (font.Face, error) {
	f, err := opentype.Parse(ttf)
	if err != nil {
		return nil, err
	}
	return opentype.NewFace(f, &opentype.FaceOptions{
		Size:    points,
		DPI:     72,
		Hinting: font.HintingFull,
	})
}

// wrapText greedily wraps text into lines that fit within maxWidth using dc's current font face.
func wrapText(dc *gg.Context, text string, maxWidth float64) []string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}
	var lines []string
	line := words[0]
	for _, w := range words[1:] {
		candidate := line + " " + w
		width, _ := dc.MeasureString(candidate)
		if width > maxWidth {
			lines = append(lines, line)
			line = w
		} else {
			line = candidate
		}
	}
	lines = append(lines, line)
	return lines
}
