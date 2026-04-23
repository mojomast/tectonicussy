# Tectonic

Plate Tectonics for Home Maintenance Scheduling. Model your house as a system of tectonic plates, track stress accumulation, predict elastic rebound (failures), identify seismic gaps (overdue maintenance), and see aftershock cascades when one system fails.

## Install

```bash
go build -o tectonic .
```

Or run directly:
```bash
go run . init --name "My House" --age 10 --climate temperate
```

## Usage

```bash
# Initialize your house profile
./tectonic init --name "My House" --age 10 --climate temperate

# View overall status with ASCII diagram
./tectonic status

# Inspect a single plate
./tectonic inspect roof

# Mark a plate as repaired (resets stress)
./tectonic repair roof

# Show overdue maintenance (seismic gaps)
./tectonic gaps

# Predict elastic rebound dates
./tectonic predict

# Show cascade effects if a plate fails
./tectonic aftershocks roof
```

## Supported Plates

roof, foundation, hvac, plumbing, electrical, walls, gutters, attic

## Supported Climates

temperate, tropical, arid, cold

## Test

```bash
go test ./...
```

## How it works

- **Stress accumulation**: each plate degrades exponentially since its last maintenance.
- **Climate adjustment**: tropical, arid, and cold climates accelerate degradation.
- **Seismic gaps**: maintenance tasks that are overdue based on their recommended interval.
- **Elastic rebound prediction**: estimates when a plate’s stress will exceed its strength threshold.
- **Aftershocks**: uses an adjacency matrix to show how a failure on one plate increases stress on adjacent plates.
