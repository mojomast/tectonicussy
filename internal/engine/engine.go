package engine

import (
	"math"
	"time"

	"github.com/mojomast/tectonic/internal/models"
)

// MonthsSince returns the number of months (as float) since t.
func MonthsSince(t time.Time) float64 {
	d := time.Since(t)
	return d.Hours() / 24.0 / 30.44
}

// ComputeStress calculates current stress for a plate based on elapsed time,
// degradation model, and climate.
func ComputeStress(p models.Plate, now time.Time) float64 {
	months := MonthsSince(p.LastMaintained)
	if months < 0 {
		months = 0
	}
	// exponential degradation: stress = rate * climate * (e^(0.02*months) - 1)
	rate := p.DegradationRate * p.ClimateFactor
	stress := rate * (math.Exp(0.02*months) - 1.0)
	if stress < 0 {
		stress = 0
	}
	return stress
}

// GapStatus reports how overdue a plate is.
type GapStatus struct {
	PlateID           string
	Name              string
	IntervalMonths    int
	MonthsSinceMaint  float64
	OverdueMonths     float64
	IsGap             bool
}

// DetectGaps evaluates all plates for overdue maintenance.
func DetectGates(house *models.House, now time.Time) []GapStatus {
	var gaps []GapStatus
	for i := range house.Plates {
		p := &house.Plates[i]
		ms := MonthsSince(p.LastMaintained)
		overdue := ms - float64(p.BaseIntervalMonths)
		isGap := overdue > 0
		gaps = append(gaps, GapStatus{
			PlateID:          p.ID,
			Name:             p.Name,
			IntervalMonths:   p.BaseIntervalMonths,
			MonthsSinceMaint: ms,
			OverdueMonths:    overdue,
			IsGap:            isGap,
		})
	}
	return gaps
}

// ReboundPrediction estimates when stress will exceed strength.
type ReboundPrediction struct {
	PlateID        string
	Name           string
	CurrentStress  float64
	MonthsUntil    float64
	PredictedDate  time.Time
}

// PredictRebounds returns elastic-rebound predictions for all plates.
func PredictRebounds(house *models.House, now time.Time) []ReboundPrediction {
	var preds []ReboundPrediction
	for i := range house.Plates {
		p := &house.Plates[i]
		stress := ComputeStress(*p, now)
		if stress >= p.Strength {
			preds = append(preds, ReboundPrediction{
				PlateID:       p.ID,
				Name:          p.Name,
				CurrentStress: stress,
				MonthsUntil:   0,
				PredictedDate: now,
			})
			continue
		}
		// Solve for months when stress == strength
		// stress = rate * (e^(0.02*m) - 1)
		// m = ln(strength/rate + 1) / 0.02
		rate := p.DegradationRate * p.ClimateFactor
		if rate <= 0 {
			continue
		}
		target := p.Strength/rate + 1.0
		if target <= 1.0 {
			continue
		}
		monthsTotal := math.Log(target) / 0.02
		monthsNow := MonthsSince(p.LastMaintained)
		monthsUntil := monthsTotal - monthsNow
		if monthsUntil < 0 {
			monthsUntil = 0
		}
		preds = append(preds, ReboundPrediction{
			PlateID:       p.ID,
			Name:          p.Name,
			CurrentStress: stress,
			MonthsUntil:   monthsUntil,
			PredictedDate: now.Add(time.Duration(monthsUntil*30.44*24) * time.Hour),
		})
	}
	return preds
}

// Aftershock represents a secondary stress increase on an adjacent plate.
type Aftershock struct {
	PlateID      string
	Name         string
	StressIncrease float64
	NewStress    float64
}

// Aftershocks computes cascade effects if a given plate fails.
func Aftershocks(house *models.House, plateID string, now time.Time) []Aftershock {
	var results []Aftershock
	// Find current stress of source plate
	var sourceStress float64
	for _, p := range house.Plates {
		if p.ID == plateID {
			sourceStress = ComputeStress(p, now)
			break
		}
	}
	for i := range house.Plates {
		p := &house.Plates[i]
		if p.ID == plateID {
			continue
		}
		w := boundaryWeight(house, plateID, p.ID)
		if w <= 0 {
			continue
		}
		increase := sourceStress * w
		current := ComputeStress(*p, now)
		results = append(results, Aftershock{
			PlateID:        p.ID,
			Name:           p.Name,
			StressIncrease: increase,
			NewStress:      current + increase,
		})
	}
	return results
}

func boundaryWeight(house *models.House, from, to string) float64 {
	for _, b := range models.DefaultBoundaries {
		if (b.From == from && b.To == to) || (b.From == to && b.To == from) {
			return b.Weight
		}
	}
	return 0
}

// RefreshAll recomputes stress for every plate in the house.
func RefreshAll(house *models.House, now time.Time) {
	for i := range house.Plates {
		p := &house.Plates[i]
		p.Stress = ComputeStress(*p, now)
	}
}
