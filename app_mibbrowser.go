package main

import (
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gosnmp/gosnmp"
	"github.com/twsnmp/twsnmpfk/datastore"
)

// GetMIBTree は MIB Treeを返します。
func (a *App) GetMIBTree() []*datastore.MIBTreeEnt {
	return datastore.MIBTree
}

// FindMIBInfo は指定したMIBオブジェクトの情報を返します。
func (a *App) FindMIBInfo(name string) *datastore.MIBInfo {
	return datastore.FindMIBInfo(name)
}

type MibEnt struct {
	Name        string `json:"Name"`
	Value       string `json:"Value"`
	OID         string `json:"OID,omitempty"`
	Type        string `json:"Type,omitempty"`
	Description string `json:"Description,omitempty"`
}

func (a *App) SnmpWalk(nodeID, name string, raw bool) []*MibEnt {
	var ret []*MibEnt
	et := time.Now().Unix() + (3 * 60)
	agent, err := getSNMPAgent(nodeID)
	if err != nil {
		return ret
	}
	defer agent.Conn.Close()
	err = agent.Walk(nameToOID(name), func(variable gosnmp.SnmpPDU) error {
		if et < time.Now().Unix() {
			return fmt.Errorf("timeout")
		}
		name := datastore.MIBDB.OIDToName(variable.Name)
		value := datastore.GetMIBValueString(name, &variable, raw)
		info := datastore.FindMIBInfo(name)
		var desc, t string
		if info != nil {
			desc = info.Description
			t = info.Type
		}
		ret = append(ret, &MibEnt{
			Name:        name,
			Value:       value,
			OID:         variable.Name,
			Type:        t,
			Description: desc,
		})
		return nil
	})
	if err != nil {
		log.Println(err)
	}
	return ret
}

func (a *App) SnmpSet(nodeID, name, t, v string) string {
	agent, err := getSNMPAgent(nodeID)
	if err != nil {
		return err.Error()
	}
	defer agent.Conn.Close()
	setPDU := []gosnmp.SnmpPDU{}
	switch t {
	case "integer":
		i, err := strconv.Atoi(v)
		if err != nil {
			return err.Error()
		}
		setPDU = append(setPDU, gosnmp.SnmpPDU{
			Name:  nameToOID(name),
			Type:  gosnmp.Integer,
			Value: i,
		})
	default:
		// string
		setPDU = append(setPDU, gosnmp.SnmpPDU{
			Name:  nameToOID(name),
			Type:  gosnmp.OctetString,
			Value: []byte(v),
		})
	}
	r, err := agent.Set(setPDU)
	if err != nil {
		return err.Error()
	}
	if r.Error != gosnmp.NoError {
		return r.Error.String()
	}
	return ""
}

func getSNMPAgent(nodeID string) (*gosnmp.GoSNMP, error) {
	n := datastore.GetNode(nodeID)
	if n == nil {
		if !strings.HasPrefix(nodeID, "NET:") {
			return nil, fmt.Errorf("node not found")
		}
		nt := datastore.GetNetwork(nodeID)
		if nt == nil {
			return nil, fmt.Errorf("network node not found")
		}
		n = &datastore.NodeEnt{
			ID:        nodeID,
			IP:        nt.IP,
			SnmpMode:  nt.SnmpMode,
			Community: nt.Community,
			User:      nt.User,
			Password:  nt.Password,
			SnmpPort:  nt.SnmpPort,
		}
	}
	if n.SnmpMode == "none" {
		return nil, fmt.Errorf("snmp is disabled")
	}
	port := uint16(n.SnmpPort)
	if port == 0 {
		port = 161
	}
	agent := &gosnmp.GoSNMP{
		Target:    n.IP,
		Port:      port,
		Transport: "udp",
		Community: n.Community,
		Version:   gosnmp.Version2c,
		Timeout:   time.Duration(datastore.MapConf.Timeout) * time.Second,
		Retries:   datastore.MapConf.Retry,
		MaxOids:   gosnmp.MaxOids,
	}
	switch n.SnmpMode {
	case "v3auth":
		agent.Version = gosnmp.Version3
		agent.SecurityModel = gosnmp.UserSecurityModel
		agent.MsgFlags = gosnmp.AuthNoPriv
		agent.SecurityParameters = &gosnmp.UsmSecurityParameters{
			UserName:                 n.User,
			AuthenticationProtocol:   gosnmp.SHA,
			AuthenticationPassphrase: n.Password,
		}
	case "v3authpriv":
		agent.Version = gosnmp.Version3
		agent.SecurityModel = gosnmp.UserSecurityModel
		agent.MsgFlags = gosnmp.AuthPriv
		agent.SecurityParameters = &gosnmp.UsmSecurityParameters{
			UserName:                 n.User,
			AuthenticationProtocol:   gosnmp.SHA,
			AuthenticationPassphrase: n.Password,
			PrivacyProtocol:          gosnmp.AES,
			PrivacyPassphrase:        n.Password,
		}
	case "v3authprivex":
		agent.Version = gosnmp.Version3
		agent.SecurityModel = gosnmp.UserSecurityModel
		agent.MsgFlags = gosnmp.AuthPriv
		agent.SecurityParameters = &gosnmp.UsmSecurityParameters{
			UserName:                 n.User,
			AuthenticationProtocol:   gosnmp.SHA256,
			AuthenticationPassphrase: n.Password,
			PrivacyProtocol:          gosnmp.AES256,
			PrivacyPassphrase:        n.Password,
		}
	case "v3sha256aes128":
		agent.Version = gosnmp.Version3
		agent.SecurityModel = gosnmp.UserSecurityModel
		agent.MsgFlags = gosnmp.AuthPriv
		agent.SecurityParameters = &gosnmp.UsmSecurityParameters{
			UserName:                 n.User,
			AuthenticationProtocol:   gosnmp.SHA256,
			AuthenticationPassphrase: n.Password,
			PrivacyProtocol:          gosnmp.AES,
			PrivacyPassphrase:        n.Password,
		}
	case "v3sha512aes256":
		agent.Version = gosnmp.Version3
		agent.SecurityModel = gosnmp.UserSecurityModel
		agent.MsgFlags = gosnmp.AuthPriv
		agent.SecurityParameters = &gosnmp.UsmSecurityParameters{
			UserName:                 n.User,
			AuthenticationProtocol:   gosnmp.SHA512,
			AuthenticationPassphrase: n.Password,
			PrivacyProtocol:          gosnmp.AES256,
			PrivacyPassphrase:        n.Password,
		}
	}
	err := agent.Connect()
	if err != nil {
		log.Println(err)
		return nil, err
	}
	return agent, nil
}

func nameToOID(name string) string {
	oid := datastore.MIBDB.NameToOID(name)
	if oid == ".1" {
		oid = ".1.3"
	}
	if oid == ".0.0" {
		if matched, _ := regexp.MatchString(`\.[0-9.]+`, name); matched {
			return name
		}
	}
	return oid
}
