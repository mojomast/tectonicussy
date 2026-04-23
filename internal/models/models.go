package models

import "time"

// Climate describes local weather patterns that affect degradation.
type Climate string

const (
	ClimateTemperate Climate = "temperate"
	ClimateTropical  Climate = "tropical"
	ClimateArid      Climate = "arid"
	ClimateCold      Climate = "cold"
)

// House is the top-level tectonic model.
type House struct {
	Name      string    `json:"name"`
	AgeYears  int       `json:"age_years"`
	Climate   Climate   `json:"climate"`
	Plates    []Plate   `json:"plates"`
	CreatedAt time.Time `json:"created_at"`
}

// Plate is a major house system (roof, foundation, HVAC, etc.).
type Plate struct {
	ID                string    `json:"id"`
	Name              string    `json:"name"`
	BaseIntervalMonths int      `json:"base_interval_months"`
	LastMaintained    time.Time `json:"last_maintained"`
	Stress            float64   `json:"stress"`        // 0.0 – 1.0+
	Strength          float64   `json:"strength"`      // threshold for failure
	DegradationRate   float64   `json:"degradation_rate"` // per month
	ClimateFactor     float64   `json:"climate_factor"`
}

// Boundary represents an interface between two plates with stress transfer.
type Boundary struct {
	From   string  `json:"from"`
	To     string  `json:"to"`
	Weight float64 `json:"weight"` // 0.0 – 1.0
}

// SystemDefaults provides factory defaults for built-in plates.
var SystemDefaults = map[string]Plate{
	"roof": {
		ID: "roof", Name: "Roof",
		BaseIntervalMonths: 24, Strength: 1.0, DegradationRate: 0.025,
	},
	"foundation": {
		ID: "foundation", Name: "Foundation",
		BaseIntervalMonths: 60, Strength: 1.0, DegradationRate: 0.010,
	},
	"hvac": {
		ID: "hvac", Name: "HVAC",
		BaseIntervalMonths: 12, Strength: 1.0, DegradationRate: 0.045,
	},
	"plumbing": {
		ID: "plumbing", Name: "Plumbing",
		BaseIntervalMonths: 24, Strength: 1.0, DegradationRate: 0.020,
	},
	"electrical": {
		ID: "electrical", Name: "Electrical",
		BaseIntervalMonths: 36, Strength: 1.0, DegradationRate: 0.015,
	},
	"walls": {
		ID: "walls", Name: "Walls",
		BaseIntervalMonths: 60, Strength: 1.0, DegradationRate: 0.012,
	},
	"gutters": {
		ID: "gutters", Name: "Gutters",
		BaseIntervalMonths: 12, Strength: 1.0, DegradationRate: 0.050,
	},
	"attic": {
		ID: "attic", Name: "Attic",
		BaseIntervalMonths: 36, Strength: 1.0, DegradationRate: 0.018,
	},
}

// DefaultBoundaries defines stress-transfer links between plates.
var DefaultBoundaries = []Boundary{
	{From: "roof", To: "walls", Weight: 0.35},
	{From: "roof", To: "attic", Weight: 0.45},
	{From: "gutters", To: "foundation", Weight: 0.40},
	{From: "gutters", To: "walls", Weight: 0.25},
	{From: "plumbing", To: "foundation", Weight: 0.30},
	{From: "plumbing", To: "walls", Weight: 0.20},
	{From: "hvac", To: "attic", Weight: 0.20},
	{From: "foundation", To: "walls", Weight: 0.30},
	{From: "electrical", To: "walls", Weight: 0.15},
}

// ClimateMultiplier returns the stress-rate modifier for a climate.
func ClimateMultiplier(c Climate) float64 {
	switch c {
	case ClimateTropical:
		return 1.25
	case ClimateArid:
		return 1.10
	case ClimateCold:
		return 1.20
	default:
		return 1.0
	}
}
