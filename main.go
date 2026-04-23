package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/mojomast/tectonic/internal/engine"
	"github.com/mojomast/tectonic/internal/models"
	"github.com/mojomast/tectonic/internal/store"
	"github.com/mojomast/tectonic/internal/display"
)

func usage() {
	fmt.Fprintf(os.Stderr, "Tectonic — Plate Tectonics for Home Maintenance\n\n")
	fmt.Fprintf(os.Stderr, "Usage:\n")
	fmt.Fprintf(os.Stderr, "  tectonic init [--name NAME] [--age YEARS] [--climate CLIMATE]\n")
	fmt.Fprintf(os.Stderr, "  tectonic status\n")
	fmt.Fprintf(os.Stderr, "  tectonic inspect <plate>\n")
	fmt.Fprintf(os.Stderr, "  tectonic repair <plate>\n")
	fmt.Fprintf(os.Stderr, "  tectonic predict\n")
	fmt.Fprintf(os.Stderr, "  tectonic gaps\n")
	fmt.Fprintf(os.Stderr, "  tectonic aftershocks <plate>\n")
	fmt.Fprintf(os.Stderr, "\nPlates: roof, foundation, hvac, plumbing, electrical, walls, gutters, attic\n")
	fmt.Fprintf(os.Stderr, "Climates: temperate, tropical, arid, cold\n")
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	now := time.Now()
	path := store.DefaultPath()

	switch cmd {
	case "init":
		runInit(os.Args[2:])
	case "status":
		runStatus(path, now)
	case "inspect":
		runInspect(path, os.Args[2:], now)
	case "repair":
		runRepair(path, os.Args[2:], now)
	case "predict":
		runPredict(path, now)
	case "gaps":
		runGaps(path, now)
	case "aftershocks":
		runAftershocks(path, os.Args[2:], now)
	default:
		usage()
		os.Exit(1)
	}
}

func runInit(args []string) {
	fs := flag.NewFlagSet("init", flag.ExitOnError)
	name := fs.String("name", "My House", "House name")
	age := fs.Int("age", 0, "House age in years")
	climateStr := fs.String("climate", "temperate", "Climate type")
	if err := fs.Parse(args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	climate := models.Climate(strings.ToLower(*climateStr))
	cm := models.ClimateMultiplier(climate)

	// Seed plates with defaults
	var plates []models.Plate
	for id, def := range models.SystemDefaults {
		p := def
		p.ClimateFactor = cm
		// Stagger last maintained so older houses show realistic stress/gaps
		monthsAgo := def.BaseIntervalMonths/2 + *age
		p.LastMaintained = time.Now().AddDate(0, -monthsAgo, 0)
		plates = append(plates, p)
		_ = id
	}

	house := models.House{
		Name:      *name,
		AgeYears:  *age,
		Climate:   climate,
		Plates:    plates,
		CreatedAt: time.Now(),
	}

	path := store.DefaultPath()
	if err := store.Save(path, &house); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to save house: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("House '%s' initialized at %s\n", house.Name, path)
}

func loadHouse(path string) *models.House {
	house, err := store.Load(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
	return house
}

func runStatus(path string, now time.Time) {
	house := loadHouse(path)
	engine.RefreshAll(house, now)
	display.HouseStatus(house, now)
	display.HouseDiagram(house, now)
}

func runInspect(path string, args []string, now time.Time) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Usage: tectonic inspect <plate>")
		os.Exit(1)
	}
	house := loadHouse(path)
	display.PlateDetail(house, args[0], now)
}

func runRepair(path string, args []string, now time.Time) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Usage: tectonic repair <plate>")
		os.Exit(1)
	}
	plateID := args[0]
	house := loadHouse(path)
	found := false
	for i := range house.Plates {
		if house.Plates[i].ID == plateID {
			house.Plates[i].LastMaintained = now
			house.Plates[i].Stress = 0
			found = true
			break
		}
	}
	if !found {
		fmt.Fprintf(os.Stderr, "Plate '%s' not found.\n", plateID)
		os.Exit(1)
	}
	if err := store.Save(path, house); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to save: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Repaired '%s' — stress reset to 0%%.\n", plateID)
}

func runPredict(path string, now time.Time) {
	house := loadHouse(path)
	display.PredictionsTable(house, now)
}

func runGaps(path string, now time.Time) {
	house := loadHouse(path)
	display.GapsTable(house, now)
}

func runAftershocks(path string, args []string, now time.Time) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Usage: tectonic aftershocks <plate>")
		os.Exit(1)
	}
	house := loadHouse(path)
	display.AftershocksTable(house, args[0], now)
}
