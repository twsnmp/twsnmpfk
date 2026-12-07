package datastore

import (
	"encoding/json"
	"sort"

	"go.etcd.io/bbolt"
)

const configBackupBucket = "configBackups"

// ConfigBackupEnt stores a retrieved device configuration snapshot via SSH.
type ConfigBackupEnt struct {
	ID        string `json:"ID"`
	NodeID    string `json:"NodeID"`
	NodeName  string `json:"NodeName"`
	Command   string `json:"Command"`
	Content   string `json:"Content"`
	Hash      string `json:"Hash"`
	Changed   bool   `json:"Changed"`
	DiffText  string `json:"DiffText,omitempty"`
	CreatedAt int64  `json:"CreatedAt"`
}

// SaveConfigBackup persists a ConfigBackupEnt in bbolt.
func SaveConfigBackup(bkp *ConfigBackupEnt) error {
	if db == nil {
		return ErrDBNotOpen
	}
	if bkp.ID == "" {
		bkp.ID = makeKey()
	}
	raw, err := json.Marshal(bkp)
	if err != nil {
		return err
	}
	return db.Update(func(tx *bbolt.Tx) error {
		b, err := tx.CreateBucketIfNotExists([]byte(configBackupBucket))
		if err != nil {
			return err
		}
		return b.Put([]byte(bkp.ID), raw)
	})
}

// ListConfigBackups returns config backups (optionally filtered by nodeID) sorted newest first.
func ListConfigBackups(nodeID string) ([]*ConfigBackupEnt, error) {
	if db == nil {
		return nil, ErrDBNotOpen
	}
	list := []*ConfigBackupEnt{}
	err := db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte(configBackupBucket))
		if b == nil {
			return nil
		}
		return b.ForEach(func(k, v []byte) error {
			var ent ConfigBackupEnt
			if err := json.Unmarshal(v, &ent); err == nil {
				if nodeID == "" || ent.NodeID == nodeID {
					list = append(list, &ent)
				}
			}
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].CreatedAt > list[j].CreatedAt
	})
	return list, nil
}

// DeleteConfigBackup removes a config backup by ID.
func DeleteConfigBackup(id string) error {
	if db == nil {
		return ErrDBNotOpen
	}
	return db.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte(configBackupBucket))
		if b == nil {
			return nil
		}
		return b.Delete([]byte(id))
	})
}
