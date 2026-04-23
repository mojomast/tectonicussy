package display

import (
	"fmt"
	"strings"
	"time"

	"github.com/mojomast/tectonic/internal/engine"
	"github.com/mojomast/tectonic/internal/models"
)

// ANSI colors
const (
	Reset  = "\033[0m"
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Blue   = "\033[34m"
	Cyan   = "\033[36m"
	Bold   = "\033[1m"
)

func colorForStress(stress float64) string {
	switch {
	case stress >= 0.80:
		return Red
	case stress >= 0.50:
		return Yellow
	default:
		return Green
	}
}

func bar(stress float64, width int) string {
	filled := int(stress * float64(width))
	if filled > width {
		filled = width
	}
	if filled < 0 {
		filled = 0
	}
	return "[" + strings.Repeat("#", filled) + strings.Repeat("-", width-filled) + "]"
}

// HouseStatus prints the ASCII status table.
func HouseStatus(house *models.House, now time.Time) {
	fmt.Printf("%s🏠 %s%s%s (Age: %d yrs, Climate: %s)\n\n", Bold, Cyan, house.Name, Reset, house.AgeYears, house.Climate)
	fmt.Printf("%-12s %-8s %-10s %-18s %-10s\n", "PLATE", "STRESS", "BAR", "LAST MAINTAINED", "STATUS")
	fmt.Println(strings.Repeat("-", 70))
	for i := range house.Plates {
		p := &house.Plates[i]
		p.Stress = engine.ComputeStress(*p, now)
		col := colorForStress(p.Stress)
		status := "Stable"
		if p.Stress >= 1.0 {
			status = Red + "CRITICAL" + Reset
		} else if p.Stress >= 0.8 {
			status = Red + "DANGER" + Reset
		} else if p.Stress >= 0.5 {
			status = Yellow + "Warning" + Reset
		} else {
			status = Green + "OK" + Reset
		}
		last := p.LastMaintained.Format("2006-01-02")
		fmt.Printf("%-12s %s%-6.1f%%%s %-10s %-18s %s\n",
			p.Name, col, p.Stress*100, Reset,
			bar(p.Stress, 10), last, status)
	}
	fmt.Println()
	fmt.Println("Legend: " + Green + "■ OK  " + Yellow + "■ Warning  " + Red + "■ Danger/Critical" + Reset)
}

// PlateDetail shows detailed info for a single plate.
func PlateDetail(house *models.House, plateID string, now time.Time) {
	for i := range house.Plates {
		p := &house.Plates[i]
		if p.ID != plateID {
			continue
		}
		p.Stress = engine.ComputeStress(*p, now)
		fmt.Printf("%s%s — %s%s\n", Bold, p.Name, p.ID, Reset)
		fmt.Printf("  Stress:       %.1f%% %s\n", p.Stress*100, bar(p.Stress, 20))
		fmt.Printf("  Strength:     %.1f%%\n", p.Strength*100)
		fmt.Printf("  Degradation:  %.3f / month\n", p.DegradationRate)
		fmt.Printf("  Climate mult: %.2f\n", p.ClimateFactor)
		fmt.Printf("  Interval:     %d months\n", p.BaseIntervalMonths)
		fmt.Printf("  Last repair:  %s\n", p.LastMaintained.Format("2006-01-02"))
		// Show adjacent boundaries
		fmt.Println("  Boundaries:")
		for _, b := range models.DefaultBoundaries {
			if b.From == plateID || b.To == plateID {
				other := b.From
				if other == plateID {
					other = b.To
				}
				fmt.Printf("    → %s (transfer %.0f%%)\n", other, b.Weight*100)
			}
		}
		return
	}
	fmt.Printf("Plate '%s' not found.\n", plateID)
}

// GapsTable prints overdue maintenance items.
func GapsTable(house *models.House, now time.Time) {
	gaps := engine.DetectGates(house, now)
	fmt.Printf("%s🌋 Seismic Gaps (Overdue Maintenance)%s\n\n", Bold, Reset)
	fmt.Printf("%-12s %-10s %-10s %-10s\n", "PLATE", "INTERVAL", "SINCE", "OVERDUE")
	fmt.Println(strings.Repeat("-", 50))
	found := false
	for _, g := range gaps {
		if !g.IsGap {
			continue
		}
		found = true
		col := Yellow
		if g.OverdueMonths >= 12 {
			col = Red
		}
		fmt.Printf("%-12s %-10d %s%-10.1f%s %s%-10.1f%s\n",
			g.Name, g.IntervalMonths,
			col, g.MonthsSinceMaint, Reset,
			col, g.OverdueMonths, Reset)
	}
	if !found {
		fmt.Println(Green + "No seismic gaps detected — great job!" + Reset)
	}
	fmt.Println()
}

// PredictionsTable prints upcoming elastic rebound predictions.
func PredictionsTable(house *models.House, now time.Time) {
	preds := engine.PredictRebounds(house, now)
	fmt.Printf("%s🔮 Elastic Rebound Predictions%s\n\n", Bold, Reset)
	fmt.Printf("%-12s %-10s %-14s %-12s\n", "PLATE", "STRESS", "MONTHS UNTIL", "DATE")
	fmt.Println(strings.Repeat("-", 55))
	for _, pr := range preds {
		col := Green
		if pr.MonthsUntil <= 3 {
			col = Red
		} else if pr.MonthsUntil <= 12 {
			col = Yellow
		}
		monthsStr := fmt.Sprintf("%.1f", pr.MonthsUntil)
		if pr.MonthsUntil == 0 {
			monthsStr = "NOW"
		}
		fmt.Printf("%-12s %-10.1f%% %s%-14s%s %-12s\n",
			pr.Name, pr.CurrentStress*100,
			col, monthsStr, Reset,
			pr.PredictedDate.Format("2006-01"))
	}
	fmt.Println()
}

// AftershocksTable prints cascade effects.
func AftershocksTable(house *models.House, plateID string, now time.Time) {
	shocks := engine.Aftershocks(house, plateID, now)
	var sourceName string
	for _, p := range house.Plates {
		if p.ID == plateID {
			sourceName = p.Name
			break
		}
	}
	if sourceName == "" {
		fmt.Printf("Plate '%s' not found.\n", plateID)
		return
	}
	fmt.Printf("%s⚡ Aftershocks if %s fails%s\n\n", Bold, sourceName, Reset)
	if len(shocks) == 0 {
		fmt.Println("No fault interactions defined for this plate.")
		return
	}
	fmt.Printf("%-12s %-14s %-14s %-14s\n", "PLATE", "CURRENT", "INCREASE", "NEW")
	fmt.Println(strings.Repeat("-", 60))
	for _, s := range shocks {
		col := Green
		if s.NewStress >= 0.8 {
			col = Red
		} else if s.NewStress >= 0.5 {
			col = Yellow
		}
		fmt.Printf("%-12s %-14.1f%% %-14.1f%% %s%-14.1f%%%s\n",
			s.Name, (s.NewStress-s.StressIncrease)*100,
			s.StressIncrease*100,
			col, s.NewStress*100, Reset)
	}
	fmt.Println()
}

// HouseDiagram prints a simple ASCII house with stress colors.
func HouseDiagram(house *models.House, now time.Time) {
	fmt.Printf("%sASCII House Diagram%s\n", Bold, Reset)
	// Roof
	roofStress := 0.0
	for _, p := range house.Plates {
		if p.ID == "roof" {
			roofStress = engine.ComputeStress(p, now)
		}
	}
	col := colorForStress(roofStress)
	fmt.Printf("         %s  ______  %s\n", col, Reset)
	fmt.Printf("        %s /      \\ %s\n", col, Reset)
	fmt.Printf("       %s/        \\%s\n", col, Reset)
	// Attic
	atticStress := 0.0
	for _, p := range house.Plates {
		if p.ID == "attic" {
			atticStress = engine.ComputeStress(p, now)
		}
	}
	acol := colorForStress(atticStress)
	fmt.Printf("      %s|   Attic   |%s\n", acol, Reset)
	// Walls / interior
	wallStress := 0.0
	hvacStress := 0.0
	plumbStress := 0.0
	elecStress := 0.0
	for _, p := range house.Plates {
		s := engine.ComputeStress(p, now)
		switch p.ID {
		case "walls":
			wallStress = s
		case "hvac":
			hvacStress = s
		case "plumbing":
			plumbStress = s
		case "electrical":
			elecStress = s
		}
	}
	wcol := colorForStress(wallStress)
	hcol := colorForStress(hvacStress)
	pcol := colorForStress(plumbStress)
	ecol := colorForStress(elecStress)
	fmt.Printf("     %s|  HVAC  |  Plumbing  |%s\n", hcol, pcol)
	fmt.Printf("     %s|  Elec  |   Walls    |%s\n", ecol, wcol)
	// Foundation
	foundStress := 0.0
	for _, p := range house.Plates {
		if p.ID == "foundation" {
			foundStress = engine.ComputeStress(p, now)
		}
	}
	fcol := colorForStress(foundStress)
	fmt.Printf("     %s|____________________|%s\n", fcol, Reset)
	fmt.Printf("     %s|     Foundation     |%s\n", fcol, Reset)
	fmt.Printf("      %s‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾%s\n", fcol, Reset)
	fmt.Println()
}
