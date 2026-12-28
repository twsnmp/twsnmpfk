package topology

import (
	"context"
	"sync"
)

// RunnerConfig controls concurrency and rate limits when collecting from multiple devices.
type RunnerConfig struct {
	MaxConcurrency int // max concurrent devices (default 8)
}

// CollectAll executes all applicable collectors across targets with bounded global concurrency
// and strict per-IP serialization (at most 1 active session per target IP at a time).
func CollectAll(ctx context.Context, targets []TargetDevice, collectors []Collector, cfg RunnerConfig) []*DeviceObservation {
	if len(targets) == 0 || len(collectors) == 0 {
		return nil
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
	var wg sync.WaitGroup

	for _, t := range targets {
		target := t
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				return
			}

			ipMu := getIPLock(target.IP)
			ipMu.Lock()
			defer ipMu.Unlock()

			snmpSucceeded := false
			for _, col := range collectors {
				if ctx.Err() != nil {
					return
				}
				if !col.CanCollect(target) {
					continue
				}
				// SSH collector is a fallback/supplement when SNMP didn't yield LLDP/CDP/FDB/L3
				if col.Name() == "ssh" && snmpSucceeded {
					continue
				}
				obs, err := col.Collect(ctx, target)
				if err != nil || obs == nil {
					continue
				}
				if col.Name() == "snmp" && (len(obs.LLDPNeighbors) > 0 || len(obs.CDPNeighbors) > 0 || len(obs.FDBEntries) > 0 || len(obs.L3Neighbors) > 0) {
					snmpSucceeded = true
				}
				mu.Lock()
				observations = append(observations, obs)
				mu.Unlock()
			}
		}()
	}

	wg.Wait()
	return observations
}
