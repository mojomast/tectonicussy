package main

import (
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mojomast/tectonic/internal/engine"
	"github.com/mojomast/tectonic/internal/models"
	"github.com/mojomast/tectonic/internal/store"
)

func TestClimateMultiplier(t *testing.T) {
	tests := []struct {
		climate models.Climate
		want    float64
	}{
		{models.ClimateTemperate, 1.0},
		{models.ClimateTropical, 1.25},
		{models.ClimateArid, 1.10},
		{models.ClimateCold, 1.20},
	}
	for _, tc := range tests {
		got := models.ClimateMultiplier(tc.climate)
		if got != tc.want {
			t.Errorf("ClimateMultiplier(%q) = %v, want %v", tc.climate, got, tc.want)
		}
	}
}

func TestComputeStressZero(t *testing.T) {
	p := models.Plate{
		DegradationRate: 0.02,
		ClimateFactor:   1.0,
		LastMaintained:  time.Now(),
	}
	stress := engine.ComputeStress(p, time.Now())
	if stress > 1e-9 {
		t.Errorf("expected stress ~0 for just-maintained plate, got %v", stress)
	}
}

func TestComputeStressAccumulation(t *testing.T) {
	p := models.Plate{
		DegradationRate: 0.02,
		ClimateFactor:   1.0,
		LastMaintained:  time.Now().AddDate(0, -12, 0),
	}
	stress := engine.ComputeStress(p, time.Now())
	if stress <= 0 {
		t.Errorf("expected positive stress after 12 months, got %v", stress)
	}
	// exponential model: 0.02*(e^(0.24)-1) ≈ 0.0254
	want := 0.02 * (math.Exp(0.02*12) - 1)
	if math.Abs(stress-want) > 1e-4 {
		t.Errorf("stress mismatch: got %v, want %v", stress, want)
	}
}

func TestComputeStressClimateAdjustment(t *testing.T) {
	base := models.Plate{
		DegradationRate: 0.02,
		LastMaintained:  time.Now().AddDate(0, -12, 0),
	}
	base.ClimateFactor = 1.0
	 temperate := engine.ComputeStress(base, time.Now())
	base.ClimateFactor = 1.25
	tropical := engine.ComputeStress(base, time.Now())
	if tropical <= temperate {
		t.Errorf("tropical stress %v should exceed temperate %v", tropical, temperate)
	}
}

func TestDetectGapsNone(t *testing.T) {
	house := &models.House{
		Plates: []models.Plate{
			{ID: "roof", Name: "Roof", BaseIntervalMonths: 12, LastMaintained: time.Now()},
		},
	}
	gaps := engine.DetectGates(house, time.Now())
	if len(gaps) != 1 {
		t.Fatalf("expected 1 gap result, got %d", len(gaps))
	}
	if gaps[0].IsGap {
		t.Errorf("expected no gap for recently maintained roof")
	}
}

func TestDetectGapsOverdue(t *testing.T) {
	house := &models.House{
		Plates: []models.Plate{
			{ID: "gutters", Name: "Gutters", BaseIntervalMonths: 12, LastMaintained: time.Now().AddDate(0, -24, 0)},
		},
	}
	gaps := engine.DetectGates(house, time.Now())
	if len(gaps) != 1 {
		t.Fatalf("expected 1 gap result, got %d", len(gaps))
	}
	if !gaps[0].IsGap {
		t.Errorf("expected gap for gutters overdue by 12 months")
	}
	if gaps[0].OverdueMonths < 11 {
		t.Errorf("expected overdue ~12 months, got %v", gaps[0].OverdueMonths)
	}
}

func TestPredictReboundsCritical(t *testing.T) {
	house := &models.House{
		Plates: []models.Plate{
			{
				ID: "foundation", Name: "Foundation",
				BaseIntervalMonths: 60, Strength: 1.0,
				DegradationRate: 0.50, ClimateFactor: 1.0,
				LastMaintained: time.Now().AddDate(0, -100, 0),
			},
		},
	}
	preds := engine.PredictRebounds(house, time.Now())
	if len(preds) != 1 {
		t.Fatalf("expected 1 prediction, got %d", len(preds))
	}
	if preds[0].MonthsUntil > 0.01 {
		t.Errorf("expected immediate rebound for super-stressed plate, got %v months", preds[0].MonthsUntil)
	}
}

func TestPredictReboundsFuture(t *testing.T) {
	house := &models.House{
		Plates: []models.Plate{
			{
				ID: "walls", Name: "Walls",
				BaseIntervalMonths: 60, Strength: 1.0,
				DegradationRate: 0.01, ClimateFactor: 1.0,
				LastMaintained: time.Now(),
			},
		},
	}
	preds := engine.PredictRebounds(house, time.Now())
	if len(preds) != 1 {
		t.Fatalf("expected 1 prediction, got %d", len(preds))
	}
	if preds[0].MonthsUntil <= 0 {
		t.Errorf("expected future rebound for new plate, got %v months", preds[0].MonthsUntil)
	}
}

func TestAftershocksTransfer(t *testing.T) {
	house := &models.House{
		Plates: []models.Plate{
			{ID: "roof", Name: "Roof", DegradationRate: 0.05, ClimateFactor: 1.0, LastMaintained: time.Now().AddDate(0, -12, 0)},
			{ID: "attic", Name: "Attic", DegradationRate: 0.01, ClimateFactor: 1.0, LastMaintained: time.Now()},
			{ID: "walls", Name: "Walls", DegradationRate: 0.01, ClimateFactor: 1.0, LastMaintained: time.Now()},
		},
	}
	shocks := engine.Aftershocks(house, "roof", time.Now())
	foundAttic := false
	for _, s := range shocks {
		if s.PlateID == "attic" {
			foundAttic = true
			if s.StressIncrease <= 0 {
				t.Errorf("expected positive stress increase to attic, got %v", s.StressIncrease)
			}
		}
	}
	if !foundAttic {
		t.Errorf("expected attic in aftershock list")
	}
}

func TestAftershocksNoBoundary(t *testing.T) {
	house := &models.House{
		Plates: []models.Plate{
			{ID: "hvac", Name: "HVAC", DegradationRate: 0.05, ClimateFactor: 1.0, LastMaintained: time.Now().AddDate(0, -12, 0)},
			{ID: "foundation", Name: "Foundation", DegradationRate: 0.01, ClimateFactor: 1.0, LastMaintained: time.Now()},
		},
	}
	shocks := engine.Aftershocks(house, "hvac", time.Now())
	for _, s := range shocks {
		if s.PlateID == "foundation" {
			t.Errorf("expected no boundary hvac->foundation, but found aftershock")
		}
	}
}

func TestStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "house.json")
	house := &models.House{
		Name:     "Test House",
		AgeYears: 5,
		Climate:  models.ClimateCold,
		Plates: []models.Plate{
			{ID: "roof", Name: "Roof", LastMaintained: time.Now()},
		},
	}
	if err := store.Save(path, house); err != nil {
		t.Fatalf("save failed: %v", err)
	}
	loaded, err := store.Load(path)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if loaded.Name != house.Name {
		t.Errorf("name mismatch: %q vs %q", loaded.Name, house.Name)
	}
	if loaded.Climate != house.Climate {
		t.Errorf("climate mismatch: %q vs %q", loaded.Climate, house.Climate)
	}
}

func TestStoreLoadMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.json")
	_, err := store.Load(path)
	if err == nil {
		t.Errorf("expected error for missing file")
	}
}

func TestRepairResetsStress(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "house.json")
	house := &models.House{
		Plates: []models.Plate{
			{ID: "roof", Name: "Roof", DegradationRate: 0.1, ClimateFactor: 1.0, LastMaintained: time.Now().AddDate(0, -12, 0)},
		},
	}
	store.Save(path, house)

	// simulate repair
	loaded, _ := store.Load(path)
	now := time.Now()
	for i := range loaded.Plates {
		if loaded.Plates[i].ID == "roof" {
			loaded.Plates[i].LastMaintained = now
			loaded.Plates[i].Stress = 0
		}
	}
	store.Save(path, loaded)

	reloaded, _ := store.Load(path)
	stress := engine.ComputeStress(reloaded.Plates[0], now)
	if stress > 1e-9 {
		t.Errorf("expected stress ~0 after repair, got %v", stress)
	}
}

func TestMainCLIInit(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "house.json")
	os.Setenv("HOME", dir)
	// override default path logic indirectly by writing to known path
	// init writes to ~/.tectonic/house.json, so set HOME
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()
	os.Args = []string{"tectonic", "init", "--name", "CLI House", "--age", "10", "--climate", "arid"}
	main()
	if _, err := os.Stat(path); os.IsNotExist(err) {
		// The binary uses os.UserHomeDir which respects HOME on linux
		// but our test may have it in a subdir
		alt := filepath.Join(dir, ".tectonic", "house.json")
		if _, err2 := os.Stat(alt); os.IsNotExist(err2) {
			t.Fatalf("init did not create file at %s or %s", path, alt)
		}
	}
}
