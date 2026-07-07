package output

import (
	"fmt"
	"io"
	"strings"
)

// Bar is one progress bar: a labeled value out of max.
type Bar struct {
	Label string
	Value float64
	Max   float64
}

// ProgressSource is implemented by result types that have one or more
// bounded, bar-worthy metrics (e.g. CPU usage%, RAM used/total). Only
// commands with a genuinely bounded value opt in — Print returns a
// clear error for --format=progress on one that doesn't, rather than
// guessing at a meaningless bar.
type ProgressSource interface {
	Bars() []Bar
}

const (
	gridColumns = 2 // bars per row: a "2 by Y" grid, Y = ceil(len(bars)/2)
	barWidth    = 20
	labelWidth  = 10
)

// renderGrid lays bars out gridColumns per row, wrapping to a new row
// every gridColumns bars.
func renderGrid(w io.Writer, bars []Bar) error {
	if len(bars) == 0 {
		_, err := fmt.Fprintln(w, "no progress bars")
		return err
	}

	for i := 0; i < len(bars); i += gridColumns {
		row := bars[i:min(i+gridColumns, len(bars))]
		cells := make([]string, len(row))
		for j, b := range row {
			cells[j] = renderBar(b)
		}
		if _, err := fmt.Fprintln(w, strings.Join(cells, "   ")); err != nil {
			return err
		}
	}
	return nil
}

func renderBar(b Bar) string {
	pct := 0.0
	if b.Max > 0 {
		pct = clamp01(b.Value / b.Max)
	}

	filled := int(pct*barWidth + 0.5)
	bar := strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled)

	return fmt.Sprintf("%-*s [%s] %5.1f%%", labelWidth, b.Label, bar, pct*100)
}

func clamp01(v float64) float64 {
	switch {
	case v < 0:
		return 0
	case v > 1:
		return 1
	default:
		return v
	}
}
