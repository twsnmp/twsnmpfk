package datastore

import (
	"encoding/json"
	"log"
	"math"
	"strings"
	"time"

	"go.etcd.io/bbolt"
)

type PortEnt struct {
	ID         string   `json:"ID"`
	Name       string   `json:"Name"`
	Polling    string   `json:"Polling"`
	Index      string   `json:"Index"`
	X          int      `json:"X"`
	Y          int      `json:"Y"`
	State      string   `json:"State"`
	IsLAG      bool     `json:"IsLAG,omitempty"`
	LAGMembers []string `json:"LAGMembers,omitempty"`
	VLAN       int      `json:"VLAN,omitempty"`
}

type NetworkEnt struct {
	ID           string    `json:"ID"`
	Name         string    `json:"Name"`
	Descr        string    `json:"Descr"`
	IP           string    `json:"IP"`
	SnmpMode     string    `json:"SnmpMode"`
	Community    string    `json:"Community"`
	User         string    `json:"User"`
	Password     string    `json:"Password"`
	SnmpPort     int       `json:"SnmpPort"`
	GNMIPort     string    `json:"GNMIPort,omitempty"`
	GNMIEncoding string    `json:"GNMIEncoding,omitempty"`
	GNMIUser     string    `json:"GNMIUser,omitempty"`
	GNMIPassword string    `json:"GNMIPassword,omitempty"`
	SSHUser      string    `json:"SSHUser,omitempty"`
	SSHPassword  string    `json:"SSHPassword,omitempty"`
	PublicKey    string    `json:"PublicKey,omitempty"`
	URL          string    `json:"URL"`
	ArpWatch     bool      `json:"ArpWatch"`
	Unmanaged    bool      `json:"Unmanaged"`
	HPorts       int       `json:"HPorts"`
	X            int       `json:"X"`
	Y            int       `json:"Y"`
	W            int       `json:"W"`
	H            int       `json:"H"`
	SystemID     string    `json:"SystemID"`
	Error        string    `json:"Error"`
	LLDP         bool      `json:"LLDP"`
	Ports        []PortEnt `json:"Ports"`
	PosLocked    bool      `json:"PosLocked,omitempty"`
	Role         string    `json:"Role,omitempty"`
	AltIPs       []string  `json:"AltIPs,omitempty"`
	AltMACs      []string  `json:"AltMACs,omitempty"`
	SerialNumber string    `json:"SerialNumber,omitempty"`
	VLAN         int       `json:"VLAN,omitempty"`
	IsSTPRoot     bool      `json:"IsSTPRoot,omitempty"`
	STPRootID     string    `json:"STPRootID,omitempty"`
	DisplayMode   string    `json:"DisplayMode,omitempty"`   // "" | "grid" | "device"
	DeviceModelID string    `json:"DeviceModelID,omitempty"` // Device catalog ID
	ImageWidth    int       `json:"ImageWidth,omitempty"`    // Panel display width in px (default 480)
}

func AddNetwork(n *NetworkEnt) error {
	st := time.Now()
	for {
		n.ID = makeKey()
		if _, ok := networks.Load(n.ID); !ok {
			break
		}
	}
	if db == nil {
		return ErrDBNotOpen
	}
	checkNetwork(n)
	s, err := json.Marshal(n)
	if err != nil {
		return err
	}
	db.Batch(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("networks"))
		return b.Put([]byte(n.ID), s)
	})
	networks.Store(n.ID, n)
	log.Printf("add network dur=%v", time.Since(st))
	return nil
}

func UpdateNetwork(n *NetworkEnt) error {
	st := time.Now()
	if db == nil {
		return ErrDBNotOpen
	}
	if _, ok := networks.Load(n.ID); !ok {
		return ErrInvalidID
	}
	checkNetwork(n)
	s, err := json.Marshal(n)
	if err != nil {
		return err
	}
	networks.Store(n.ID, n)
	db.Batch(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("networks"))
		return b.Put([]byte(n.ID), s)
	})
	log.Printf("update network dur=%v", time.Since(st))
	return nil
}

func DeleteNetwork(id string) error {
	st := time.Now()
	if db == nil {
		return ErrDBNotOpen
	}
	if _, ok := networks.Load(id); !ok {
		return ErrInvalidID
	}
	db.Batch(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("networks"))
		return b.Delete([]byte(id))
	})
	networks.Delete(id)
	log.Printf("delete network dur=%v", time.Since(st))
	return nil
}

func GetNetwork(id string) *NetworkEnt {
	if db == nil {
		return nil
	}
	if strings.HasPrefix(id, "NET:") {
		a := strings.SplitN(id, ":", 2)
		id = a[1]
	}
	if v, ok := networks.Load(id); ok {
		if n, ok := v.(*NetworkEnt); ok {
			return n
		}
	}
	return nil
}

// ForEachNetworks : Network毎の処理
func ForEachNetworks(f func(*NetworkEnt) bool) {
	networks.Range(func(_, v interface{}) bool {
		if n, ok := v.(*NetworkEnt); ok {
			return f(n)
		}
		return true
	})
}

// FindNetwork : システムIDと管理IPでNetwrorkを検索する
func FindNetwork(id, ip string) *NetworkEnt {
	var ret *NetworkEnt
	var ipMatch *NetworkEnt
	normID := strings.ToUpper(strings.TrimSpace(id))
	networks.Range(func(_, v interface{}) bool {
		if n, ok := v.(*NetworkEnt); ok {
			if normID != "" {
				if strings.EqualFold(n.SystemID, normID) {
					ret = n
					return false
				}
				for _, m := range n.AltMACs {
					if strings.EqualFold(m, normID) {
						ret = n
						return false
					}
				}
			}
			if ip != "" && ipMatch == nil {
				if n.IP == ip {
					ipMatch = n
				} else {
					for _, aip := range n.AltIPs {
						if aip == ip {
							ipMatch = n
							break
						}
					}
				}
			}
		}
		return true
	})
	if ret != nil {
		return ret
	}
	return ipMatch
}

// FindNetworkByIP : 管理IPでNetwrorkを検索する
func FindNetworkByIP(ip string) *NetworkEnt {
	if ip == "" {
		return nil
	}
	var ret *NetworkEnt
	var altMatch *NetworkEnt
	networks.Range(func(_, v interface{}) bool {
		if n, ok := v.(*NetworkEnt); ok {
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
		}
		return true
	})
	if ret != nil {
		return ret
	}
	return altMatch
}

// 保存する前にサイズを補正する
func checkNetwork(n *NetworkEnt) {
	if n.DisplayMode == "device" {
		w := n.ImageWidth
		if w <= 0 {
			w = 480
		} else if w < 240 {
			w = 240
		} else if w > 1200 {
			w = 1200
		}
		n.ImageWidth = w
		aspect := 8.0
		minH := 86
		if m := GetDeviceModel(n.DeviceModelID); m != nil {
			if m.AspectRatio > 0 {
				aspect = m.AspectRatio
			}
			if m.HasImage {
				minH = 40
			}
		}
		panelH := int(math.Round(float64(w) / aspect))
		if panelH < minH {
			panelH = minH
		}
		n.W = w
		n.H = 24 + panelH + 8
	} else {
		xMax := 5 // 最小幅は5ポート分
		yMax := 0 // 最小の高さは１ポート分
		for _, p := range n.Ports {
			if xMax < p.X {
				xMax = p.X
			}
			if yMax < p.Y {
				yMax = p.Y
			}
		}
		n.W = (xMax+1)*45 + 20
		n.H = (yMax+1)*55 + 12 + 20
	}
	n.Error = ""
	if n.HPorts < 1 {
		n.HPorts = 24
	}
	if n.SystemID == "" {
		n.SystemID = n.IP
	}
}
