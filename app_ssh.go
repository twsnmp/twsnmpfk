package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/twsnmp/twsnmpfk/backend"
	"github.com/twsnmp/twsnmpfk/datastore"
)

// SSHBatchExec executes an SSH command across the specified node IDs.
func (a *App) SSHBatchExec(nodeIDs []string, cmd string, port int, timeout int) []backend.ExecResult {
	if strings.TrimSpace(cmd) == "" || len(nodeIDs) == 0 {
		return []backend.ExecResult{}
	}
	var targetNodes []*datastore.NodeEnt
	for _, id := range nodeIDs {
		if n := datastore.GetNode(id); n != nil {
			targetNodes = append(targetNodes, n)
		}
	}
	results := backend.BatchExecuteSSH(a.ctx, targetNodes, cmd, port, timeout, 5)
	okCount := 0
	for _, r := range results {
		if r.OK {
			okCount++
		}
	}
	datastore.AddEventLog(&datastore.EventLogEnt{
		Time:  time.Now().UnixNano(),
		Type:  "user",
		Level: "info",
		Event: fmt.Sprintf("SSH batch exec (%s): %d/%d succeeded", cmd, okCount, len(results)),
	})
	return results
}

// SSHBackupConfigs retrieves configurations via SSH, saves backups, and records diffs against the previous backup.
func (a *App) SSHBackupConfigs(nodeIDs []string, cmd string, port int, timeout int) []*datastore.ConfigBackupEnt {
	if strings.TrimSpace(cmd) == "" {
		cmd = "show running-config"
	}
	if len(nodeIDs) == 0 {
		return []*datastore.ConfigBackupEnt{}
	}
	var targetNodes []*datastore.NodeEnt
	for _, id := range nodeIDs {
		if n := datastore.GetNode(id); n != nil {
			targetNodes = append(targetNodes, n)
		}
	}
	execResults := backend.BatchExecuteSSH(a.ctx, targetNodes, cmd, port, timeout, 5)
	saved := make([]*datastore.ConfigBackupEnt, 0, len(execResults))
	for _, r := range execResults {
		if !r.OK {
			continue
		}
		hash := backend.HashContent(r.Output)
		prevList, _ := datastore.ListConfigBackups(r.NodeID)
		changed := false
		diffText := ""
		if len(prevList) > 0 && prevList[0].Hash != hash {
			changed = true
			diffText = backend.ComputeLineDiff(prevList[0].Content, r.Output)
		}
		bkp := &datastore.ConfigBackupEnt{
			NodeID:    r.NodeID,
			NodeName:  r.NodeName,
			Command:   cmd,
			Content:   r.Output,
			Hash:      hash,
			Changed:   changed,
			DiffText:  diffText,
			CreatedAt: time.Now().UnixNano(),
		}
		if err := datastore.SaveConfigBackup(bkp); err == nil {
			saved = append(saved, bkp)
			if changed {
				datastore.AddEventLog(&datastore.EventLogEnt{
					Time:     time.Now().UnixNano(),
					Type:     "system",
					Level:    "info",
					NodeID:   r.NodeID,
					NodeName: r.NodeName,
					Event:    fmt.Sprintf("Config change detected on %s via SSH (%s)", r.NodeName, cmd),
				})
			}
		}
	}
	return saved
}

// GetConfigBackups returns stored SSH config backups (all if nodeID is empty).
func (a *App) GetConfigBackups(nodeID string) []*datastore.ConfigBackupEnt {
	list, err := datastore.ListConfigBackups(nodeID)
	if err != nil || list == nil {
		return []*datastore.ConfigBackupEnt{}
	}
	return list
}

// DeleteConfigBackup removes a stored SSH config backup by ID.
func (a *App) DeleteConfigBackup(id string) bool {
	return datastore.DeleteConfigBackup(id) == nil
}
