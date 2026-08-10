// Package trackingcard renders shipment tracking events as a PNG "card"
// image, similar in spirit to 17TRACK's Tracking Information panel, with
// an optional diagonal brand watermark.
package trackingcard

import (
	"image/color"
	"time"
)

// BeijingLocation is China Standard Time (UTC+8, no DST). It's the default
// Options.SourceLocation, since that's the timezone most Chinese logistics
// / tracking data providers report event times in.
var BeijingLocation = time.FixedZone("CST", 8*60*60)

// Event is a single tracking history entry.
type Event struct {
	Date              string `json:"Date"`
	StatusDescription string `json:"StatusDescription"`
	Details           string `json:"Details"`
}

// Options configures card rendering.
type Options struct {
	// TrackingNumber, if set, is shown in the top-right of the header.
	TrackingNumber string

	// Status is the headline shown under the header. If empty, it defaults
	// to the Details of the most recent event (after sorting).
	Status string

	// Brand, if non-empty, is tiled diagonally across the card as a
	// watermark. Leave empty to render without a watermark.
	Brand string

	// Watermark fine-tunes the watermark's appearance. Zero value uses
	// DefaultWatermarkOptions().
	Watermark WatermarkOptions

	// SourceLocation is the timezone Event.Date strings are expressed in.
	// Displayed times are always converted to and shown in UTC. Defaults
	// to BeijingLocation when nil.
	SourceLocation *time.Location

	// MaxEvents caps how many of the most recent events are shown, after
	// sorting newest-first. Zero uses DefaultMaxEvents (5). Pass a negative
	// number to show every event.
	MaxEvents int
}

// DefaultMaxEvents is how many of the most recent events are shown when
// Options.MaxEvents is left at zero.
const DefaultMaxEvents = 5

// WatermarkOptions controls how Brand is drawn across the card.
type WatermarkOptions struct {
	// Opacity is the watermark text alpha, from 0 (invisible) to 1 (opaque).
	Opacity float64
	// FontSize is the watermark text size in points.
	FontSize float64
	// Angle is the rotation applied to the tiled text, in degrees
	// (negative tilts the text up-to-the-right, like most stock-photo watermarks).
	Angle float64
	// SpacingX/SpacingY control the gap between repeated watermark instances.
	SpacingX float64
	SpacingY float64
	// Color is the watermark text color; its own alpha channel is ignored
	// in favor of Opacity.
	Color color.Color
}

// DefaultWatermarkOptions returns the watermark styling used when
// Options.Watermark is left as the zero value but Options.Brand is set.
func DefaultWatermarkOptions() WatermarkOptions {
	return WatermarkOptions{
		Opacity:  0.08,
		FontSize: 20,
		Angle:    -30,
		SpacingX: 220,
		SpacingY: 140,
		Color:    color.Black,
	}
}

// withDefaults returns w unchanged unless it's the exact zero value, in
// which case it returns DefaultWatermarkOptions(). This is an all-or-nothing
// swap (not a field-by-field merge) so that an explicit zero Angle isn't
// mistaken for "unset".
func (w WatermarkOptions) withDefaults() WatermarkOptions {
	if w == (WatermarkOptions{}) {
		return DefaultWatermarkOptions()
	}
	return w
}
