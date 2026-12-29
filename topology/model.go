package topology

import (
	"context"

	"github.com/twsnmp/twsnmpfk/datastore"
)

// TargetDevice describes a managed device or network container to collect topology from.
type TargetDevice struct {
	ID           string
	IsNetwork    bool
	Name         string
	IP           string
	MAC          string
	SystemID     string
	SnmpMode     string
	SnmpPort     int
	Community    string
	User         string
	Password     string
	SSHUser      string
	SSHPassword  string
	PublicKey    string
	GNMIPort     string
	GNMIEncoding string
	GNMIUser     string
	GNMIPassword string
	Unmanaged    bool
	Ports        []datastore.PortEnt
}

// Collector gathers structured topology observations from a single protocol (SNMP, gNMI, SSH, Active).
type Collector interface {
	Name() string
	CanCollect(target TargetDevice) bool
	Collect(ctx context.Context, target TargetDevice) (*DeviceObservation, error)
}

// CollectionDiagnostic records the outcome of a single protocol collection attempt on a target device.
type CollectionDiagnostic struct {
	TargetID   string `json:"TargetID"`
	TargetName string `json:"TargetName"`
	TargetIP   string `json:"TargetIP"`
	Protocol   string `json:"Protocol"` // "snmp" | "gnmi" | "ssh" | "traceroute" | "engine"
	Status     string `json:"Status"`   // "ok" | "error" | "skipped"
	Message    string `json:"Message"`
	DurationMs int64  `json:"DurationMs"`
}

// CollectionProgressEvent is emitted in real time while collecting topology data.
type CollectionProgressEvent struct {
	Phase      string `json:"Phase"` // "collect" | "infer" | "done"
	TargetID   string `json:"TargetID"`
	TargetName string `json:"TargetName"`
	TargetIP   string `json:"TargetIP"`
	Protocol   string `json:"Protocol"` // "snmp" | "gnmi" | "ssh" | "traceroute" | "engine"
	Status     string `json:"Status"`   // "running" | "ok" | "error" | "skipped"
	Message    string `json:"Message"`
	Current    int    `json:"Current"`
	Total      int    `json:"Total"`
	DurationMs int64  `json:"DurationMs"`
}

// InterfaceObs represents an interface observed on a device.
type InterfaceObs struct {
	IfIndex    int
	Name       string
	Descr      string
	MAC        string
	IfType     int64
	AdminUp    bool
	OperUp     bool
	SpeedMbps  int64
	VLAN       int
	IsLAG      bool
	LAGParent  int // ifIndex of parent LAG (0 if none)
	IPs        []string
	LLDPPortID string
}

// NeighborObs represents an LLDP / CDP / gNMI / SSH layer-2 neighbor observation.
type NeighborObs struct {
	Protocol       string // "LLDP", "CDP", "gNMI-LLDP", "SSH-LLDP", "SSH-CDP"
	LocalIfIndex   int
	LocalPortID    string
	LocalPortName  string
	RemoteSysName  string
	RemoteChassis  string
	RemoteIP       string
	RemotePortID   string
	RemotePortName string
	RemoteDescr    string
	RemotePlatform string
	Capabilities   []string
}

// STPNeighborObs represents a Spanning Tree designated bridge observation on a port.
type STPNeighborObs struct {
	LocalIfIndex     int
	LocalPortID      string
	DesignatedBridge string // normalized MAC XX:XX:XX:XX:XX:XX
	DesignatedPort   int
	PortState        int
}

// FDBObs represents a single MAC forwarding database entry.
type FDBObs struct {
	VLAN    int
	MAC     string
	Port    int // bridge port number
	IfIndex int
}

// ARPNDPObs represents an IPv4 ARP or IPv6 NDP neighbor entry.
type ARPNDPObs struct {
	IfIndex int
	IP      string
	MAC     string
	IsIPv6  bool
}

// L3NeighborObs represents an OSPF, BGP, Route NextHop, or Traceroute hop observation.
type L3NeighborObs struct {
	Protocol     string // "OSPF", "BGP", "Route", "Traceroute"
	LocalIfIndex int
	RemoteIP     string
	RemoteRtrID  string
	RemoteAS     int64
	State        string // e.g., "full", "established", "active"
	PrefixLen    int
	HopIndex     int
}

// DeviceObservation holds raw data gathered from one device via one collector.
type DeviceObservation struct {
	TargetID        string // EntityID ("NET:<id>" or "<nodeID>") when known
	TargetIP        string
	Source          string // "snmp", "gnmi", "ssh", "active"
	CollectedAt     int64
	SysName         string
	SysObjectID     string
	SysDescr        string
	ChassisID       string
	SerialNumbers   []string
	IPAddresses     []string
	MACAddresses    []string
	Capabilities    []string // "router", "bridge", "wlan", "station"
	IPForwarding    bool
	STPRootBridge   string
	IsSTPRoot       bool
	Interfaces      []InterfaceObs
	LAGMembers      map[int]int // memberIfIndex -> lagIfIndex
	LLDPNeighbors   []NeighborObs
	CDPNeighbors    []NeighborObs
	STPNeighbors    []STPNeighborObs
	FDBEntries      []FDBObs
	ARPNDPNeighbors []ARPNDPObs
	L3Neighbors     []L3NeighborObs
	NextHopSeeds    []string // extra IPs discovered for recursive seed traversal
}

// Entity represents a unified logical device resolved across IPs, MACs, ChassisIDs, and Serials.
type Entity struct {
	EntityID       string // Canonical ID on map: "NET:<netID>" or "<nodeID>"
	IsNetwork      bool
	NetworkID      string
	NodeID         string
	Name           string
	PrimaryIP      string
	AltIPs         []string
	MACs           []string
	ChassisIDs     []string
	SerialNumbers  []string
	Role           string // "gateway"|"router"|"switch"|"server"|"client"|"iot"
	IsSTPRoot      bool
	STPRootID      string
	PrimaryVLAN    int
	Ports          []datastore.PortEnt
	Interfaces     []InterfaceObs
	LAGMembers     map[int]int      // memberIfIndex -> lagIfIndex
	LAGMemberNames map[int][]string // lagIfIndex -> member port names
	Unmanaged      bool
}

// LinkEvidence represents one piece of evidence supporting an inferred link.
type LinkEvidence struct {
	Protocol   string `json:"Protocol"`
	Score      int    `json:"Score"`
	Layer      string `json:"Layer"` // "L2" | "L3"
	Detail     string `json:"Detail,omitempty"`
	ObservedBy string `json:"ObservedBy,omitempty"`
}

// InferredLink represents a consolidated topology link candidate with confidence and status.
type InferredLink struct {
	EntityID1  string         `json:"EntityID1"`
	PortID1    string         `json:"PortID1"`
	PortName1  string         `json:"PortName1,omitempty"`
	EntityID2  string         `json:"EntityID2"`
	PortID2    string         `json:"PortID2"`
	PortName2  string         `json:"PortName2,omitempty"`
	Layer      string         `json:"Layer"`      // "L2" | "L3"
	Confidence int            `json:"Confidence"` // 0-100
	Status     string         `json:"Status"`     // "confirmed" | "pending" | "suppressed"
	Reason     string         `json:"Reason"`
	Evidences  []LinkEvidence `json:"Evidences"`
	IsLAG      bool           `json:"IsLAG,omitempty"`
	LAGMembers []string       `json:"LAGMembers,omitempty"`
}

// UnregisteredNetworkProposal describes an LLDP/CDP-discovered switch not yet on the map.
type UnregisteredNetworkProposal struct {
	Name     string `json:"Name"`
	IP       string `json:"IP"`
	SystemID string `json:"SystemID"`
	Descr    string `json:"Descr"`
	ParentID string `json:"ParentID"`
}

// VirtualSwitchProposal describes an inferred unmanaged switch sitting under an access port.
type VirtualSwitchProposal struct {
	SuggestedID       string   `json:"SuggestedID"`
	Name              string   `json:"Name"`
	UplinkEntityID    string   `json:"UplinkEntityID"`
	UplinkPortID      string   `json:"UplinkPortID"`
	UplinkPortName    string   `json:"UplinkPortName"`
	DownstreamNodeIDs []string `json:"DownstreamNodeIDs"`
	MACCount          int      `json:"MACCount"`
	Confidence        int      `json:"Confidence"`
}

// DuplicateNodeProposal flags multiple map nodes that appear to belong to the same physical chassis.
type DuplicateNodeProposal struct {
	PrimaryEntityID string   `json:"PrimaryEntityID"`
	DuplicateIDs    []string `json:"DuplicateIDs"`
	MatchReason     string   `json:"MatchReason"`
}

// ExistingLineInfo summarizes an existing map line so GraphEngine respects manual/rejected links.
type ExistingLineInfo struct {
	ID         string
	NodeID1    string
	PollingID1 string
	NodeID2    string
	PollingID2 string
	Auto       bool
	Status     string
}

// InferenceOptions controls GraphEngine thresholds and behavior.
type InferenceOptions struct {
	ConfirmThreshold        int // minimum score for status="confirmed" (default 70)
	UnmanagedSwitchMinMACs  int // minimum downstream known hosts on a non-uplink port to infer unmanaged switch (default 3)
	SuppressConflictingLow  bool
	IncludePendingInResults bool
}

// DefaultInferenceOptions returns sensible defaults.
func DefaultInferenceOptions() InferenceOptions {
	return InferenceOptions{
		ConfirmThreshold:        70,
		UnmanagedSwitchMinMACs:  3,
		SuppressConflictingLow:  true,
		IncludePendingInResults: true,
	}
}

// InferenceResult is the complete output of the topology inference pipeline.
type InferenceResult struct {
	Entities             map[string]*Entity
	Links                []InferredLink
	UnregisteredNetworks []UnregisteredNetworkProposal
	VirtualSwitches      []VirtualSwitchProposal
	DuplicateNodes       []DuplicateNodeProposal
}
