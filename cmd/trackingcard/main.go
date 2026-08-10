// Command trackingcard is a thin CLI wrapper around the trackingcard
// library, useful for local testing/preview of card output.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/chekun/trackingcard"
)

func main() {
	inputPath := flag.String("in", "-", "path to JSON events file, or - for stdin")
	outPath := flag.String("out", "card.png", "output PNG path")
	trackingNum := flag.String("num", "", "tracking number to show in the header (optional)")
	status := flag.String("status", "", "headline status, e.g. \"In transit\" (optional; defaults to the latest event's Details)")
	brand := flag.String("brand", "", "brand name to tile as a diagonal watermark (optional)")
	maxEvents := flag.Int("max", trackingcard.DefaultMaxEvents, "max number of most-recent events to show (negative = show all)")
	flag.Parse()

	events, err := loadEvents(*inputPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	opts := trackingcard.Options{
		TrackingNumber: *trackingNum,
		Status:         *status,
		Brand:          *brand,
		MaxEvents:      *maxEvents,
	}

	if err := trackingcard.RenderToFile(events, opts, *outPath); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Println("wrote", *outPath)
}

func loadEvents(path string) ([]trackingcard.Event, error) {
	var r io.Reader
	if path == "-" {
		r = os.Stdin
	} else {
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		r = f
	}

	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}

	var events []trackingcard.Event
	if err := json.Unmarshal(data, &events); err != nil {
		return nil, fmt.Errorf("parsing JSON: %w", err)
	}
	return events, nil
}
