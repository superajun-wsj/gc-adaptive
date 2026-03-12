# gc-adaptive: an implementation of the Go proposal [golang/go#77587](https://github.com/golang/go/issues/77587)

gc-adaptive is a lightweight Go library that dynamically adjusts GOGC at runtime to maintain a target application GC throughput. It monitors runtime metrics and balances CPU overhead from GC with memory consumption, providing stable performance for dynamic workloads.

## TL; DR

Static GOGC values can be suboptimal for varying workloads.
gc-adaptive introduces a feedback controller that:

* Measures GC CPU usage
* Computes application throughput
* Dynamically adjusts GOGC

Benefits:

* Better CPU utilization
* Lower memory pressure
* Stable application performance

## Motivation

Go's GC pacer usually relies on a fixed GOGC, which can be inefficient under dynamic workloads.

GOGC too high:
* Memory grows rapidly
* Increased risk of OOM

GOGC too low:
* GC runs frequently
* High CPU overhead
* Lower application throughput

Adaptive control helps GOGC respond automatically to runtime conditions.

Reference: [golang/go#77587](https://github.com/golang/go/issues/77587)

## How It Works

The controller runs as a background goroutine and samples runtime metrics periodically. Each cycle:
1. Measure: Compute GC CPU fraction and application GC throughput.
2. Compare: Check against gcThroughputGoal.
3. Adjust: Update GOGC based on error, smoothed via EMA:
 - If the current GC throughput exceeds the goal, it signifies that the application has spare CPU capacity. The controller reduces `GOGC` to reclaim memory more aggressively.
 - If the current GC throughput is below the goal, it indicates that GC is consuming too much CPU. The controller increases `GOGC` to reduce GC frequency and cede more CPU time to the application.

## Quick Start

```go
go get github.com/bytedance/gc-adaptive
```

Enable via environment:

```bash
export GC_ADAPTIVE=1
```

Programmatically:

```go
import "github.com/bytedance/gc-adaptive"

gcadaptive.EnableGCAdaptive()
```

## Configuration

Environment Variables:
| Variable | Description |
|---|---|
| GC_ADAPTIVE | Enable controller (1, true, on, yes) |
| GC_ADAPTIVE_DEBUG | Enable verbose logging |
| GC_ADAPTIVE_CONTROL_PERIOD_MS | Control loop period (default 200ms) |
| GOGC_UPPER_LIMIT | Hard upper bound |
| GOGC_THPRATIO | Target gc throughput (%) (default 95.0) |
| GOGC_THPRATIO_ALPHA | Dynamic coefficient (default 0.7) |
| GC_ADAPTIVE_SIGMOID_K | Sigmoid curve steepness (default 3.0) |

Runtime API:

```go
func EnableGCAdaptive()
func DisableGCAdaptive()
func IsGCAdaptiveEnabled() bool
func SetLogger(l *log.Logger)
```

## GOGC Upper Bound Behavior

The effective upper bound for GOGC depends on whether `GOMEMLIMIT` is set.

Without `GOMEMLIMIT` :
* Uses the initial `GOGC` value (from the environment or runtime) as the upper bound.
* If `GOGC = off (-1)`, a large sentinel value (e.g. `100000`) is used as the upper bound.
* The lower bound for `GOGC` is min(initial_GOGC, 30), to keep `GOGC` within a reasonable range.

With `GOMEMLIMIT` :
* When `GOMEMLIMIT` is set, the controller derives a safe upper bound from the remaining memory headroom. Conceptually:

```
GOGC_upper ≈ (GOMEMLIMIT - HeapLive) / HeapLive * 100
```

## Stress Testing

Directory: `examples/stress/`

```bash
cd examples/stress
```

The following stress tests simulate different workload patterns.
These three stress models can reproduce the comparison scenarios presented in the Go community proposal golang/go#77587.

* Peak Stress: `bash peak-stress.sh`, comparison of three settings: Default GoGC | GOMEMLIMIT=12G | GOMEMLIMIT=12G and GC_ADAPTIVE=on
* Peak and Low Stress: `bash peak-and-low-stress.sh`
* Peak and Valleys Stress: `bash peak-and-valleys-stress.sh`, periodic peak-and-valley workload

## Compatibility

| Requirement | Description |
|---|---|
| Go Version | 1.21+ |
| Dependency | `runtime/metrics` |

## References

* [golang/go#77587](https://github.com/golang/go/issues/77587)

## License

This project is licensed under the Apache License, Version 2.0 (Apache-2.0); see the [LICENSE](LICENSE) file for details.
