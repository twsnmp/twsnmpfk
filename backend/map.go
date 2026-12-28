package backend

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/dustin/go-humanize"
	"github.com/twsnmp/twsnmpfk/datastore"
	"github.com/twsnmp/twsnmpfk/i18n"
)

func mapBackend(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()
	log.Println("start map backend")
	clearPollingState()
	datastore.ForEachNodes(func(n *datastore.NodeEnt) bool {
		updateNodeState(n)
		return true
	})
	UpdateLineState()
	go checkNewVersion()
	timer := time.NewTicker(time.Second * 10)
	newVersionTimer := time.NewTicker(time.Hour * 24)
	i := 6
	for {
		select {
		case <-ctx.Done():
			timer.Stop()
			newVersionTimer.Stop()
			log.Println("stop map backend")
			return
		case <-newVersionTimer.C:
			datastore.SaveMapData()
			go checkNewVersion()
		case <-timer.C:
			change := 0
			datastore.ForEachStateChangedNodes(func(id string) bool {
				if n := datastore.GetNode(id); n != nil {
					updateNodeState(n)
					change++
				}
				datastore.DeleteNodeStateChanged(id)
				return true
			})
			i++
			if change > 0 || i > 5 {
				UpdateLineState()
			}
			if change > 0 && i > 5 {
				checkOperationRate()
				i = 0
			}
		}
	}
}

func checkOperationRate() {
	total := 0
	down := 0
	datastore.ForEachNodes(func(n *datastore.NodeEnt) bool {
		total++
		switch n.State {
		case "normal":
		case "repair":
		case "unknown":
		default:
			down++
		}
		return true
	})

	datastore.AddEventLog(&datastore.EventLogEnt{
		Type:  "oprate",
		Level: "info",
		Event: fmt.Sprintf(i18n.Trans("node=%d,down=%d,rate=%.2f%%"), total, down, 100.0*float64(total-down)/float64(total)),
	})
}

// clearPollingState : 復帰状態のポーリング状態を不明にして、再ポーリングする
func clearPollingState() {
	datastore.ForEachPollings(func(p *datastore.PollingEnt) bool {
		if p.State == "repair" {
			p.State = "unknown"
			p.NextTime = 0
		}
		return true
	})
}

func updateNodeState(n *datastore.NodeEnt) {
	n.State = "unknown"
	datastore.ForEachPollings(func(p *datastore.PollingEnt) bool {
		if p.NodeID != n.ID || p.Level == "off" {
			return true
		}
		s := p.State
		if s == "high" {
			n.State = "high"
			return false
		}
		if s == "low" {
			n.State = "low"
			return true
		}
		if n.State == "low" {
			return true
		}
		if s == "warn" {
			n.State = "warn"
			return true
		}
		if n.State == "warn" {
			return true
		}
		if s == "repair" {
			// 復帰時に自動確認
			if !n.AutoAck {
				n.State = "repair"
				return true
			} else {
				p.State = "normal"
				s = "normal"
			}
		}
		if n.State != "unknown" {
			return true
		}
		if s == "info" {
			s = "normal"
		}
		n.State = s
		return true
	})
}

func getLineEndState(nodeID, pollingID string) (string, bool) {
	if strings.HasPrefix(nodeID, "NET:") {
		n := datastore.GetNetwork(nodeID)
		if n != nil {
			if pollingID == "" {
				if n.Error != "" {
					return "high", true
				}
				return "normal", true
			}
			for _, p := range n.Ports {
				if p.ID == pollingID {
					return p.State, true
				}
			}
		}
		return "unknown", false
	}
	node := datastore.GetNode(nodeID)
	if node == nil {
		return "unknown", true
	}
	if node.State == "unknown" {
		return "unknown", true
	}
	if pollingID != "" {
		if p := datastore.GetPolling(pollingID); p != nil {
			return p.State, true
		}
	}
	return node.State, true
}

// UpdateLineState updates state of all lines.
func UpdateLineState() {
	datastore.ForEachLines(func(l *datastore.LineEnt) bool {
		if datastore.IsRejectedLine(l) {
			return true
		}
		s1, ok1 := getLineEndState(l.NodeID1, l.PollingID1)
		if !ok1 {
			datastore.DeleteLine(l.ID)
			return true
		}
		s2, ok2 := getLineEndState(l.NodeID2, l.PollingID2)
		if !ok2 {
			datastore.DeleteLine(l.ID)
			return true
		}
		l.State1 = s1
		l.State2 = s2
		l.PollingInfo = ""
		if l.PollingID != "" {
			if p := datastore.GetPolling(l.PollingID); p != nil {
				l.State = p.State
				info, width := formatLinePollingInfo(p)
				l.PollingInfo = info
				if width > 0 {
					l.Width = width
				}
			}
		}
		return true
	})
}

func toFloat64Value(val any) (float64, bool) {
	switch tv := val.(type) {
	case float64:
		return tv, true
	case float32:
		return float64(tv), true
	case int64:
		return float64(tv), true
	case int:
		return float64(tv), true
	case uint64:
		return float64(tv), true
	default:
		return 0, false
	}
}

func formatBitsPerSec(bytesPerSec float64) string {
	if bytesPerSec < 0 {
		bytesPerSec = 0
	}
	bitsPerSec := bytesPerSec * 8.0
	switch {
	case bitsPerSec < 1000:
		return fmt.Sprintf("%.0f bps", bitsPerSec)
	case bitsPerSec < 1000*1000:
		return fmt.Sprintf("%.1f Kbps", bitsPerSec/1000.0)
	case bitsPerSec < 1000*1000*1000:
		return fmt.Sprintf("%.1f Mbps", bitsPerSec/(1000.0*1000.0))
	default:
		return fmt.Sprintf("%.1f Gbps", bitsPerSec/(1000.0*1000.0*1000.0))
	}
}

func extractLineTrafficBytesPerSec(result map[string]interface{}) (inBps, outBps float64, hasIn, hasOut bool) {
	if result == nil {
		return 0, 0, false, false
	}
	if val, ok := result["bps"]; ok {
		if v, ok := toFloat64Value(val); ok && v >= 0 {
			inBps = v
			hasIn = true
		}
	}
	if val, ok := result["obps"]; ok {
		if v, ok := toFloat64Value(val); ok && v >= 0 {
			outBps = v
			hasOut = true
		}
	}
	if hasIn || hasOut {
		return inBps, outBps, hasIn, hasOut
	}
	var hcIn, stdIn, hcOut, stdOut float64
	var hasHCIn, hasStdIn, hasHCOut, hasStdOut bool
	for k, val := range result {
		if !strings.HasSuffix(k, "_PS") {
			continue
		}
		v, ok := toFloat64Value(val)
		if !ok || v < 0 {
			continue
		}
		switch {
		case k == "ifHCInOctets_PS" || strings.HasPrefix(k, "ifHCInOctets."):
			hcIn += v
			hasHCIn = true
		case k == "ifInOctets_PS" || strings.HasPrefix(k, "ifInOctets."):
			stdIn += v
			hasStdIn = true
		case k == "ifHCOutOctets_PS" || strings.HasPrefix(k, "ifHCOutOctets."):
			hcOut += v
			hasHCOut = true
		case k == "ifOutOctets_PS" || strings.HasPrefix(k, "ifOutOctets."):
			stdOut += v
			hasStdOut = true
		}
	}
	if hasHCIn {
		inBps = hcIn
		hasIn = true
	} else if hasStdIn {
		inBps = stdIn
		hasIn = true
	}
	if hasHCOut {
		outBps = hcOut
		hasOut = true
	} else if hasStdOut {
		outBps = stdOut
		hasOut = true
	}
	return inBps, outBps, hasIn, hasOut
}

func formatLinePollingInfo(p *datastore.PollingEnt) (string, int) {
	if p == nil {
		return "", 0
	}
	if p.Result != nil {
		// twsnmpfk stores bps/obps and *_PS in Bytes/sec (octets per second)
		if inBps, outBps, hasIn, hasOut := extractLineTrafficBytesPerSec(p.Result); hasIn || hasOut {
			totalBytes := 0.0
			if hasIn {
				totalBytes += inBps
			}
			if hasOut {
				totalBytes += outBps
			}
			w := int(totalBytes / (1024 * 1024 * 10))
			if w > 5 {
				w = 5
			}
			if w < 1 {
				w = 1
			}
			switch {
			case hasIn && hasOut:
				return formatBitsPerSec(inBps) + " / " + formatBitsPerSec(outBps), w
			case hasIn:
				return formatBitsPerSec(inBps), w
			default:
				return formatBitsPerSec(outBps), w
			}
		}
		if val, ok := p.Result["pps"]; ok {
			if pps, ok := toFloat64Value(val); ok && pps >= 0 {
				return humanize.Commaf(pps) + "PPS", 0
			}
		}
		if val, ok := p.Result["rtt"]; ok {
			if rttNs, ok := toFloat64Value(val); ok && rttNs > 0 {
				var info string
				if rttNs >= 1e9 {
					info = fmt.Sprintf("%.2f s", rttNs/1e9)
				} else if rttNs >= 1e6 {
					info = fmt.Sprintf("%.1f ms", rttNs/1e6)
				} else if rttNs >= 1e3 {
					info = fmt.Sprintf("%.0f µs", rttNs/1e3)
				} else {
					info = fmt.Sprintf("%.0f ns", rttNs)
				}
				if lossVal, ok := p.Result["loss"]; ok {
					if loss, ok := toFloat64Value(lossVal); ok && (loss > 0 || p.Mode == "smoke") {
						info = fmt.Sprintf("%s (%.0f%% loss)", info, loss)
					}
				}
				return info, 0
			}
		}
		if lossVal, ok := p.Result["loss"]; ok {
			if loss, ok := toFloat64Value(lossVal); ok && loss > 0 {
				return fmt.Sprintf("%.0f%% loss", loss), 0
			}
		}
		if val, ok := p.Result["rate"]; ok {
			if rate, ok := toFloat64Value(val); ok {
				return fmt.Sprintf("%.1f%%", rate), 0
			}
		}
		if val, ok := p.Result["errorRate"]; ok {
			if rate, ok := toFloat64Value(val); ok {
				return fmt.Sprintf("%.1f%%", rate), 0
			}
		}
		if val, ok := p.Result["val"]; ok {
			if v, ok := toFloat64Value(val); ok {
				if v == float64(int64(v)) {
					return fmt.Sprintf("%.0f", v), 0
				}
				return fmt.Sprintf("%.2f", v), 0
			}
		}
		if val, ok := p.Result["avg"]; ok {
			if v, ok := toFloat64Value(val); ok {
				if v == float64(int64(v)) {
					return fmt.Sprintf("%.0f", v), 0
				}
				return fmt.Sprintf("%.2f", v), 0
			}
		}
		if val, ok := p.Result["count"]; ok {
			if c, ok := toFloat64Value(val); ok {
				return fmt.Sprintf("%.0f", c), 0
			}
		}
	}
	if p.State != "" {
		return strings.ToUpper(p.State), 0
	}
	return "", 0
}

func checkNewVersion() {
	if versionCheckState > 1 {
		return
	}
	url := "https://lhx98.linkclub.jp/twise.co.jp/cgi-bin/twsnmpfk.cgi?ver=" + version
	resp, err := http.Get(url)
	if err != nil {
		log.Printf("check new version err=%v", err)
		return
	}
	defer resp.Body.Close()
	ba, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("check new version err=%v", err)
		return
	}
	l := "warn"
	sv := strings.TrimSpace(string(ba))
	if cmpVersion(version, sv) >= 0 {
		versionCheckState = 1
		l = "info"
	} else {
		versionCheckState = 2
	}
	datastore.AddEventLog(&datastore.EventLogEnt{
		Type:  "system",
		Level: l,
		Event: fmt.Sprintf(i18n.Trans("TWSNMP verison this=%s latest=%s"), version, sv),
	})
}

func cmpVersion(mv, sv string) int {
	mv = strings.ReplaceAll(mv, "(", " ")
	mv = strings.ReplaceAll(mv, "v", "")
	mv = strings.ReplaceAll(mv, "x", "0")
	sv = strings.ReplaceAll(sv, "v", "")
	mva := strings.Split(mv, ".")
	sva := strings.Split(sv, ".")
	for i := 0; i < len(mva) && i < len(sva) && i < 3; i++ {
		sn, err := strconv.ParseInt(sva[i], 10, 64)
		if err != nil {
			log.Println(err)
			return 0
		}
		mn, err := strconv.ParseInt(mva[i], 10, 64)
		if err != nil {
			log.Println(err)
			return 0
		}
		if sn > mn {
			return -1
		}
		if sn < mn {
			return 1
		}
	}
	return 0
}
