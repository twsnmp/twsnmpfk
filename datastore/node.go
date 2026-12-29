package datastore

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"go.etcd.io/bbolt"
)

type NodeEnt struct {
	ID           string   `json:"ID"`
	Name         string   `json:"Name"`
	Descr        string   `json:"Descr"`
	Icon         string   `json:"Icon"`
	Image        string   `json:"Image"`
	State        string   `json:"State"`
	X            int      `json:"X"`
	Y            int      `json:"Y"`
	IP           string   `json:"IP"`
	MAC          string   `json:"MAC"`
	Vendor       string   `json:"Vendor"`
	SnmpMode     string   `json:"SnmpMode"`
	Community    string   `json:"Community"`
	User         string   `json:"User"`
	SSHUser      string   `json:"SSHUser"`
	SSHPassword  string   `json:"SSHPassword,omitempty"`
	Password     string   `json:"Password"`
	GNMIPort     string   `json:"GNMIPort"`
	GNMIEncoding string   `json:"GNMIEncoding"`
	GNMIUser     string   `json:"GNMIUser"`
	GNMIPassword string   `json:"GNMIPassword"`
	PublicKey    string   `json:"PublicKey"`
	URL          string   `json:"URL"`
	AddrMode     string   `json:"AddrMode"`
	AutoAck      bool     `json:"AutoAck"`
	Loc          string   `json:"Loc"`
	SnmpPort     int      `json:"SnmpPort"`
	PosLocked    bool     `json:"PosLocked,omitempty"`
	Role         string   `json:"Role,omitempty"` // "gateway"|"router"|"switch"|"server"|"client"|"iot"
	AltIPs       []string `json:"AltIPs,omitempty"`
	AltMACs      []string `json:"AltMACs,omitempty"`
	SerialNumber string   `json:"SerialNumber,omitempty"`
	VLAN         int      `json:"VLAN,omitempty"`
}

func loadMapData() error {
	if db == nil {
		return ErrDBNotOpen
	}
	err := db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("nodes"))
		if b == nil {
			return nil
		}
		_ = b.ForEach(func(k, v []byte) error {
			var n NodeEnt
			if err := json.Unmarshal(v, &n); err == nil {
				if n.SSHUser != "" && n.SSHPassword == "" && n.Password != "" && !strings.HasPrefix(n.SnmpMode, "v3") {
					n.SSHPassword = n.Password
				}
				nodes.Store(n.ID, &n)
			}
			return nil
		})
		b = tx.Bucket([]byte("items"))
		if b != nil {
			_ = b.ForEach(func(k, v []byte) error {
				var di DrawItemEnt
				if err := json.Unmarshal(v, &di); err == nil {
					items.Store(di.ID, &di)
				}
				return nil
			})
		}
		b = tx.Bucket([]byte("networks"))
		if b != nil {
			_ = b.ForEach(func(k, v []byte) error {
				var n NetworkEnt
				if err := json.Unmarshal(v, &n); err == nil {
					networks.Store(n.ID, &n)
				}
				return nil
			})
		}
		b = tx.Bucket([]byte("lines"))
		if b != nil {
			_ = b.ForEach(func(k, v []byte) error {
				var l LineEnt
				if err := json.Unmarshal(v, &l); err == nil {
					lines.Store(l.ID, &l)
				}
				return nil
			})
		}
		now := time.Now().UnixNano()
		b = tx.Bucket([]byte("pollings"))
		if b != nil {
			_ = b.ForEach(func(k, v []byte) error {
				var p PollingEnt
				if err := json.Unmarshal(v, &p); err == nil {
					if p.Result == nil {
						p.Result = make(map[string]interface{})
					}
					if p.NextTime < now {
						p.NextTime = now
						now += 1000 * 1000 * 500
					}
					pollings.Store(p.ID, &p)
				}
				return nil
			})
		}
		return nil
	})
	return err
}

func AddNode(n *NodeEnt) error {
	st := time.Now()
	if db == nil {
		return ErrDBNotOpen
	}
	for {
		n.ID = makeKey()
		if _, ok := nodes.Load(n.ID); !ok {
			break
		}
	}
	s, err := json.Marshal(n)
	if err != nil {
		return err
	}
	db.Batch(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("nodes"))
		return b.Put([]byte(n.ID), s)
	})
	nodes.Store(n.ID, n)
	log.Printf("AddNode name=%s dur=%v", n.Name, time.Since(st))
	return nil
}

// UpdateNode updates and persists an existing node to bbolt and memory.
func UpdateNode(n *NodeEnt) error {
	st := time.Now()
	if db == nil {
		return ErrDBNotOpen
	}
	s, err := json.Marshal(n)
	if err != nil {
		return err
	}
	err = db.Batch(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("nodes"))
		if b == nil {
			return nil
		}
		return b.Put([]byte(n.ID), s)
	})
	if err != nil {
		return err
	}
	nodes.Store(n.ID, n)
	log.Printf("UpdateNode name=%s dur=%v", n.Name, time.Since(st))
	return nil
}

// SaveNodes persists multiple nodes in a single bbolt batch.
func SaveNodes(list []*NodeEnt) error {
	if db == nil {
		return ErrDBNotOpen
	}
	return db.Batch(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("nodes"))
		if b == nil {
			return nil
		}
		for _, n := range list {
			s, err := json.Marshal(n)
			if err == nil {
				_ = b.Put([]byte(n.ID), s)
				nodes.Store(n.ID, n)
			}
		}
		return nil
	})
}

func DeleteNode(nodeID string) error {
	st := time.Now()
	if db == nil {
		return ErrDBNotOpen
	}
	if _, ok := nodes.Load(nodeID); !ok {
		return ErrInvalidID
	}
	db.Batch(func(tx *bbolt.Tx) error {
		if b := tx.Bucket([]byte("memo")); b != nil {
			b.Delete([]byte(nodeID))
		}
		if b := tx.Bucket([]byte("images")); b != nil {
			b.Delete([]byte(nodeID))
		}
		if b := tx.Bucket([]byte("nodes")); b != nil {
			return b.Delete([]byte(nodeID))
		}
		return nil
	})
	nodes.Delete(nodeID)
	delList := []string{}
	pollings.Range(func(k, v interface{}) bool {
		if v.(*PollingEnt).NodeID == nodeID {
			delList = append(delList, k.(string))
		}
		return true
	})
	DeletePollings(delList)
	ForEachArp(func(e *ArpEnt) bool {
		if e.NodeID == nodeID {
			e.NodeID = ""
		}
		return true
	})
	log.Printf("DeleteNode dur=%v", time.Since(st))
	return nil
}

func GetNode(nodeID string) *NodeEnt {
	if db == nil {
		return nil
	}
	if n, ok := nodes.Load(nodeID); ok {
		return n.(*NodeEnt)
	}
	return nil
}

func FindNodeFromIP(ip string) *NodeEnt {
	if ip == "" {
		return nil
	}
	var ret *NodeEnt
	var altMatch *NodeEnt
	ForEachNodes(func(n *NodeEnt) bool {
		if n.IP == ip {
			ret = n
			return false
		}
		if altMatch == nil {
			for _, aip := range n.AltIPs {
				if aip == ip {
					altMatch = n
					break
				}
			}
		}
		return true
	})
	if ret != nil {
		return ret
	}
	return altMatch
}

func FindNodeFromName(name string) *NodeEnt {
	var ret *NodeEnt
	ForEachNodes(func(n *NodeEnt) bool {
		if n.Name == name {
			ret = n
			return false
		}
		return true
	})
	return ret
}

func FindNodeFromMAC(mac string) *NodeEnt {
	var ret *NodeEnt
	var altMatch *NodeEnt
	if mac == "" {
		return ret
	}
	norm := strings.ToUpper(strings.TrimSpace(mac))
	nodes.Range(func(_, p interface{}) bool {
		nd := p.(*NodeEnt)
		if nd.MAC != "" && (strings.HasPrefix(nd.MAC, mac) || strings.HasPrefix(strings.ToUpper(nd.MAC), norm)) {
			ret = nd
			return false
		}
		if altMatch == nil {
			for _, amac := range nd.AltMACs {
				if strings.EqualFold(amac, norm) {
					altMatch = nd
					break
				}
			}
		}
		return true
	})
	if ret != nil {
		return ret
	}
	return altMatch
}

// FindNodeFromSerial finds a node matching an ENTITY-MIB serial number.
func FindNodeFromSerial(serial string) *NodeEnt {
	serial = strings.TrimSpace(serial)
	if serial == "" {
		return nil
	}
	var ret *NodeEnt
	ForEachNodes(func(n *NodeEnt) bool {
		if n.SerialNumber != "" && strings.EqualFold(n.SerialNumber, serial) {
			ret = n
			return false
		}
		return true
	})
	return ret
}

func ForEachNodes(f func(*NodeEnt) bool) {
	nodes.Range(func(_, p interface{}) bool {
		return f(p.(*NodeEnt))
	})
}

func saveAllNodes() error {
	st := time.Now()
	if db == nil {
		return ErrDBNotOpen
	}
	db.Batch(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("nodes"))
		nodes.Range(func(_, p interface{}) bool {
			pn := p.(*NodeEnt)
			s, err := json.Marshal(pn)
			if err == nil {
				b.Put([]byte(pn.ID), s)
			}
			return true
		})
		b = tx.Bucket([]byte("items"))
		items.Range(func(_, p interface{}) bool {
			di := p.(*DrawItemEnt)
			s, err := json.Marshal(di)
			if err == nil {
				b.Put([]byte(di.ID), s)
			}
			return true
		})
		b = tx.Bucket([]byte("networks"))
		networks.Range(func(_, p interface{}) bool {
			n := p.(*NetworkEnt)
			s, err := json.Marshal(n)
			if err == nil {
				b.Put([]byte(n.ID), s)
			}
			return true
		})
		return nil
	})
	log.Printf("saveAllNodes dur=%v", time.Since(st))
	return nil
}

// SetNodeStateChanged :
func SetNodeStateChanged(id string) {
	lastNodeChanged = time.Now()
	stateChangedNodes.Store(id, true)
}

func DeleteNodeStateChanged(id string) {
	stateChangedNodes.Delete(id)
}

func ForEachStateChangedNodes(f func(string) bool) {
	stateChangedNodes.Range(func(id, _ interface{}) bool {
		return f(id.(string))
	})
}

// SaveNodeMemo saves a memo related to the specified node.
func SaveNodeMemo(nodeID, memo string) error {
	return db.Batch(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("memo"))
		if b == nil {
			return fmt.Errorf("memo bucket not found")
		}
		return b.Put([]byte(nodeID), []byte(memo))
	})
}

// GetNodeMemo retrieves a memo related to the specified node.
func GetNodeMemo(nodeID string) string {
	memo := ""
	db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("memo"))
		if b == nil {
			return fmt.Errorf("memo bucket not found")
		}
		if v := b.Get([]byte(nodeID)); v != nil {
			memo = strings.Clone(string(v))
		}
		return nil
	})
	return memo
}

// SaveNodeImage saves an appearance image related to the specified node.
func SaveNodeImage(nodeID, imgData string) error {
	return db.Batch(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("images"))
		if b == nil {
			return fmt.Errorf("images bucket not found")
		}
		if imgData == "" {
			return b.Delete([]byte(nodeID))
		}
		return b.Put([]byte(nodeID), []byte(imgData))
	})
}

// GetNodeImage retrieves an appearance image related to the specified node.
func GetNodeImage(nodeID string) string {
	img := ""
	db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("images"))
		if b == nil {
			return fmt.Errorf("images bucket not found")
		}
		if v := b.Get([]byte(nodeID)); v != nil {
			img = strings.Clone(string(v))
		}
		return nil
	})
	return img
}
