package topology

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// RunnerConfig controls concurrency, rate limits, and optional live progress reporting.
type RunnerConfig struct {
	MaxConcurrency int // max concurrent devices (default 8)
	OnProgress     func(CollectionProgressEvent)
}

// CollectAll executes all applicable collectors across targets with bounded global concurrency
// and strict per-IP serialization (at most 1 active session per target IP at a time).
func CollectAll(ctx context.Context, targets []TargetDevice, collectors []Collector, cfg RunnerConfig) []*DeviceObservation {
	obs, _ := CollectAllWithDiagnostics(ctx, targets, collectors, cfg)
	return obs
}

// CollectAllWithDiagnostics executes all applicable collectors across targets and returns both
// the collected observations and per-protocol diagnostic records (including errors and skips).
func CollectAllWithDiagnostics(ctx context.Context, targets []TargetDevice, collectors []Collector, cfg RunnerConfig) ([]*DeviceObservation, []CollectionDiagnostic) {
	if len(targets) == 0 || len(collectors) == 0 {
		return nil, nil
	}
	maxConc := cfg.MaxConcurrency
	if maxConc <= 0 {
		maxConc = 8
	}

	sem := make(chan struct{}, maxConc)
	var ipLocks sync.Map // IP -> *sync.Mutex
	getIPLock := func(ip string) *sync.Mutex {
		v, _ := ipLocks.LoadOrStore(ip, &sync.Mutex{})
		return v.(*sync.Mutex)
	}

	var mu sync.Mutex
	var observations []*DeviceObservation
	var diagnostics []CollectionDiagnostic
	var completed int32
	total := len(targets)
	var wg sync.WaitGroup

	emit := func(ev CollectionProgressEvent) {
		if cfg.OnProgress != nil {
			cfg.OnProgress(ev)
		}
	}

	for _, t := range targets {
		target := t
		wg.Add(1)
		go func() {
			defer wg.Done()
			counted := false
			markCompleted := func() int {
				if !counted {
					counted = true
					return int(atomic.AddInt32(&completed, 1))
				}
				return int(atomic.LoadInt32(&completed))
			}
			defer func() {
				markCompleted()
			}()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				return
			}

			ipMu := getIPLock(target.IP)
			ipMu.Lock()
			defer ipMu.Unlock()

			tName := target.Name
			if tName == "" {
				tName = target.IP
			}
			var applicable []Collector
			for _, col := range collectors {
				if col.CanCollect(target) {
					applicable = append(applicable, col)
				}
			}
			snmpSucceeded := false
			gnmiSucceeded := false
			for idx, col := range applicable {
				if ctx.Err() != nil {
					return
				}
				isLast := idx == len(applicable)-1
				proto := col.Name()
				// SSH collector is a fallback/supplement when SNMP/gNMI didn't yield topology data
				if proto == "ssh" && (snmpSucceeded || gnmiSucceeded) {
					skipMsg := "SNMP succeeded"
					if !snmpSucceeded && gnmiSucceeded {
						skipMsg = "gNMI succeeded"
					}
					diag := CollectionDiagnostic{
						TargetID:   target.ID,
						TargetName: tName,
						TargetIP:   target.IP,
						Protocol:   proto,
						Status:     "skipped",
						Message:    skipMsg,
					}
					mu.Lock()
					diagnostics = append(diagnostics, diag)
					mu.Unlock()
					cur := int(atomic.LoadInt32(&completed))
					if isLast {
						cur = markCompleted()
					}
					emit(CollectionProgressEvent{
						Phase:      "collect",
						TargetID:   target.ID,
						TargetName: tName,
						TargetIP:   target.IP,
						Protocol:   proto,
						Status:     "skipped",
						Message:    diag.Message,
						Current:    cur,
						Total:      total,
					})
					continue
				}

				emit(CollectionProgressEvent{
					Phase:      "collect",
					TargetID:   target.ID,
					TargetName: tName,
					TargetIP:   target.IP,
					Protocol:   proto,
					Status:     "running",
					Message:    fmt.Sprintf("Collecting via %s...", strings.ToUpper(proto)),
					Current:    int(atomic.LoadInt32(&completed)),
					Total:      total,
				})

				start := time.Now()
				obs, err := col.Collect(ctx, target)
				durMs := time.Since(start).Milliseconds()

				cur := int(atomic.LoadInt32(&completed))
				if isLast {
					cur = markCompleted()
				}

				if err != nil {
					diag := CollectionDiagnostic{
						TargetID:   target.ID,
						TargetName: tName,
						TargetIP:   target.IP,
						Protocol:   proto,
						Status:     "error",
						Message:    err.Error(),
						DurationMs: durMs,
					}
					mu.Lock()
					diagnostics = append(diagnostics, diag)
					mu.Unlock()
					emit(CollectionProgressEvent{
						Phase:      "collect",
						TargetID:   target.ID,
						TargetName: tName,
						TargetIP:   target.IP,
						Protocol:   proto,
						Status:     "error",
						Message:    diag.Message,
						Current:    cur,
						Total:      total,
						DurationMs: durMs,
					})
					continue
				}
				if obs == nil {
					continue
				}
				hasTopoData := len(obs.LLDPNeighbors) > 0 || len(obs.CDPNeighbors) > 0 || len(obs.FDBEntries) > 0 || len(obs.L3Neighbors) > 0
				if proto == "snmp" && hasTopoData {
					snmpSucceeded = true
				}
				if proto == "gnmi" && (hasTopoData || len(obs.Interfaces) > 0 || len(obs.ARPNDPNeighbors) > 0) {
					gnmiSucceeded = true
				}
				summary := summarizeObservation(obs)
				diag := CollectionDiagnostic{
					TargetID:   target.ID,
					TargetName: tName,
					TargetIP:   target.IP,
					Protocol:   proto,
					Status:     "ok",
					Message:    summary,
					DurationMs: durMs,
				}
				mu.Lock()
				observations = append(observations, obs)
				diagnostics = append(diagnostics, diag)
				mu.Unlock()
				emit(CollectionProgressEvent{
					Phase:      "collect",
					TargetID:   target.ID,
					TargetName: tName,
					TargetIP:   target.IP,
					Protocol:   proto,
					Status:     "ok",
					Message:    summary,
					Current:    cur,
					Total:      total,
					DurationMs: durMs,
				})
			}
		}()
	}

	wg.Wait()
	return observations, diagnostics
}

func summarizeObservation(obs *DeviceObservation) string {
	if obs == nil {
		return "no data"
	}
	var parts []string
	if len(obs.Interfaces) > 0 {
		parts = append(parts, fmt.Sprintf("IF:%d", len(obs.Interfaces)))
	}
	if len(obs.LLDPNeighbors) > 0 {
		parts = append(parts, fmt.Sprintf("LLDP:%d", len(obs.LLDPNeighbors)))
	}
	if len(obs.CDPNeighbors) > 0 {
		parts = append(parts, fmt.Sprintf("CDP:%d", len(obs.CDPNeighbors)))
	}
	if len(obs.FDBEntries) > 0 {
		parts = append(parts, fmt.Sprintf("FDB:%d", len(obs.FDBEntries)))
	}
	if len(obs.ARPNDPNeighbors) > 0 {
		parts = append(parts, fmt.Sprintf("ARP:%d", len(obs.ARPNDPNeighbors)))
	}
	if len(obs.L3Neighbors) > 0 {
		parts = append(parts, fmt.Sprintf("L3:%d", len(obs.L3Neighbors)))
	}
	if len(parts) == 0 {
		return "no topology data"
	}
	return strings.Join(parts, ", ")
}
