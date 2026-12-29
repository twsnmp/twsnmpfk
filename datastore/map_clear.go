package datastore

import (
	"fmt"
	"sync"

	"go.etcd.io/bbolt"
)

// ClearMapResult summarizes the number of map elements present or removed.
type ClearMapResult struct {
	Nodes     int `json:"Nodes"`
	Networks  int `json:"Networks"`
	DrawItems int `json:"DrawItems"`
	Lines     int `json:"Lines"`
	Pollings  int `json:"Pollings"`
}

// GetMapElementCounts returns current counts of map elements in memory.
func GetMapElementCounts() ClearMapResult {
	var res ClearMapResult
	nodes.Range(func(_, _ any) bool {
		res.Nodes++
		return true
	})
	networks.Range(func(_, _ any) bool {
		res.Networks++
		return true
	})
	items.Range(func(_, _ any) bool {
		res.DrawItems++
		return true
	})
	lines.Range(func(_, _ any) bool {
		res.Lines++
		return true
	})
	pollings.Range(func(_, _ any) bool {
		res.Pollings++
		return true
	})
	return res
}

// ClearMapElements atomically removes all topology map elements (nodes, networks,
// draw items, lines, pollings, and AI anomaly results) while preserving system
// configurations, background images, PKI, sensors, and other logs.
func ClearMapElements() (*ClearMapResult, error) {
	if db == nil {
		return nil, ErrDBNotOpen
	}

	res := GetMapElementCounts()

	err := db.Update(func(tx *bbolt.Tx) error {
		buckets := [][]byte{
			[]byte("nodes"),
			[]byte("networks"),
			[]byte("items"),
			[]byte("lines"),
			[]byte("pollings"),
			[]byte("ai"),
		}
		for _, b := range buckets {
			if err := tx.DeleteBucket(b); err != nil && err != bbolt.ErrBucketNotFound {
				return fmt.Errorf("delete bucket %s: %w", string(b), err)
			}
			if _, err := tx.CreateBucketIfNotExists(b); err != nil {
				return fmt.Errorf("recreate bucket %s: %w", string(b), err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	clearSyncMap := func(m *sync.Map) {
		m.Range(func(k, _ any) bool {
			m.Delete(k)
			return true
		})
	}
	clearSyncMap(&nodes)
	clearSyncMap(&networks)
	clearSyncMap(&items)
	clearSyncMap(&lines)
	clearSyncMap(&pollings)
	clearSyncMap(&stateChangedNodes)

	return &res, nil
}
