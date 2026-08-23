# kilnfeed

Rotary kiln feed scale coordination service. Manages weigh-bridge integration,
feeder rate setpoints, kiln rotation readiness, feed FSM transitions, process-clock
dosing windows, and interlocked valve/gate actuation for cement and lime kilns.

## Build

```bash
make build
make test
```

## Run

```bash
go run ./cmd/kilnfeed
```

## Benzhi

See `BENZHI_README.md` for container packaging.
