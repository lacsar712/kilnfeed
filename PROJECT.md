# kilnfeed

Rotary kiln feed scale coordination for cement and lime production.

## Domain

- **kiln** — rotation monitor, zone temperature registry, readiness gating
- **feeder** — screw and belt feeders with coordinated start/stop and trim
- **weigh** — scale stability, tare, calibration, dosing-window integration
- **fsm** — kiln and feed state machines with illegal-transition guards
- **clock** — process clock for dosing windows vs wall clock
- **interlock** — feed guard and gate lease locks
- **store** — kiln snapshots, feed schedules, stats persistence
- **stats** — per-kiln feed rate accumulators and registry
- **app** — orchestrates warm-up, tare, dose, run, trim, hold cycle

## Requirements

- Go 1.22+
- `go test ./... -count=1` must pass
