package datastore

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"go.etcd.io/bbolt"
)

type LineEnt struct {
	ID          string   `json:"ID"`
	NodeID1     string   `json:"NodeID1"`
	PollingID1  string   `json:"PollingID1"`
	State1      string   `json:"State1"`
	NodeID2     string   `json:"NodeID2"`
	PollingID2  string   `json:"PollingID2"`
	State2      string   `json:"State2"`
	PollingID   string   `json:"PollingID"`
	Width       int      `json:"Width"`
	State       string   `json:"State"`
	Info        string   `json:"Info"`
	PollingInfo string   `json:"PollingInfo,omitempty"`
	Port        string   `json:"Port"`
	Auto        bool     `json:"Auto,omitempty"`
	Status      string   `json:"Status,omitempty"` // ""|"confirmed"|"pending"|"rejected"
	Score       int      `json:"Score,omitempty"`  // 0-100 confidence score
	Layer       string   `json:"Layer,omitempty"`  // "L2"|"L3"
	Evidences   []string `json:"Evidences,omitempty"`
}

// IsRejectedLine returns true when a line was explicitly rejected by the user.
func IsRejectedLine(l *LineEnt) bool {
	return l != nil && l.Status == "rejected"
}

// IsPendingLine returns true when a line is awaiting user approval.
func IsPendingLine(l *LineEnt) bool {
	return l != nil && l.Status == "pending"
}

// FormatLineDisplayInfo returns the combined polling measurement and static memo for display.
func FormatLineDisplayInfo(l *LineEnt) string {
	if l == nil {
		return ""
	}
	if l.PollingInfo != "" && l.Info != "" && l.Info != l.PollingInfo {
		return fmt.Sprintf("%s (%s)", l.PollingInfo, l.Info)
	}
	if l.PollingInfo != "" {
		return l.PollingInfo
	}
	return l.Info
}

func AddLine(l *LineEnt) error {
	st := time.Now()
	for {
		l.ID = makeKey()
		if _, ok := lines.Load(l.ID); !ok {
			break
		}
	}
	if db == nil {
		return ErrDBNotOpen
	}
	toSave := *l
	toSave.PollingInfo = ""
	s, err := json.Marshal(&toSave)
	if err != nil {
		return err
	}
	db.Batch(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("lines"))
		return b.Put([]byte(l.ID), s)
	})
	lines.Store(l.ID, l)
	log.Printf("AddLine dur=%v", time.Since(st))
	return nil
}

func UpdateLine(l *LineEnt) error {
	st := time.Now()
	if db == nil {
		return ErrDBNotOpen
	}
	if _, ok := lines.Load(l.ID); !ok {
		return ErrInvalidID
	}
	toSave := *l
	toSave.PollingInfo = ""
	s, err := json.Marshal(&toSave)
	if err != nil {
		return err
	}
	db.Batch(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("lines"))
		return b.Put([]byte(l.ID), s)
	})
	lines.Store(l.ID, l)
	log.Printf("UpdateLine dur=%v", time.Since(st))
	return nil
}

func DeleteLine(lineID string) error {
	st := time.Now()
	if db == nil {
		return ErrDBNotOpen
	}
	if _, ok := lines.Load(lineID); !ok {
		return ErrInvalidID
	}
	db.Batch(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("lines"))
		return b.Delete([]byte(lineID))
	})
	lines.Delete(lineID)
	log.Printf("delte line dur=%v", time.Since(st))
	return nil
}

func GetLine(lineID string) *LineEnt {
	if db == nil {
		return nil
	}
	if n, ok := lines.Load(lineID); ok {
		return n.(*LineEnt)
	}
	return nil
}

// ForEachLines : Line毎の処理
func ForEachLines(f func(*LineEnt) bool) {
	lines.Range(func(_, v interface{}) bool {
		return f(v.(*LineEnt))
	})
}

// HasLine : 同じラインを探す
func HasLine(l1 *LineEnt, isNet bool) bool {
	return FindLineByEndpoints(l1, isNet) != nil
}

// FindLineByEndpoints finds an existing line matching l1's endpoints (and ports when isNet is true).
func FindLineByEndpoints(l1 *LineEnt, isNet bool) *LineEnt {
	var ret *LineEnt
	if l1 == nil {
		return nil
	}
	lines.Range(func(_, v interface{}) bool {
		if l2, ok := v.(*LineEnt); ok {
			if isNet {
				if l1.NodeID1 == l2.NodeID1 && l1.PollingID1 == l2.PollingID1 &&
					l1.NodeID2 == l2.NodeID2 && l1.PollingID2 == l2.PollingID2 {
					ret = l2
					return false
				}
				if l1.NodeID1 == l2.NodeID2 && l1.PollingID1 == l2.PollingID2 &&
					l1.NodeID2 == l2.NodeID1 && l1.PollingID2 == l2.PollingID1 {
					ret = l2
					return false
				}
			} else {
				if l1.NodeID1 == l2.NodeID1 && l1.NodeID2 == l2.NodeID2 {
					ret = l2
					return false
				}
				if l1.NodeID1 == l2.NodeID2 && l1.NodeID2 == l2.NodeID1 {
					ret = l2
					return false
				}
			}
		}
		return true
	})
	return ret
}
