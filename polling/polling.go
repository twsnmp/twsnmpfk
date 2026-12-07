// Package polling : ポーリング処理
package polling

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Songmu/timeout"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/robertkrimen/otto"
	"github.com/twsnmp/twsnmpfk/cmd"
	"github.com/twsnmp/twsnmpfk/datastore"
	"github.com/twsnmp/twsnmpfk/i18n"
	"github.com/twsnmp/twsnmpfk/notify"
	"github.com/twsnmp/twsnmpfk/wol"
)

const maxPolling = 300

var (
	doPollingCh  chan string
	busyPollings sync.Map
)
var stopPolling = false
var checkingPolling = false
var paused = false
var pauseMu sync.RWMutex

// Pause pauses polling execution.
func Pause() {
	pauseMu.Lock()
	defer pauseMu.Unlock()
	paused = true
	log.Println("polling paused")
}

// Resume resumes polling execution.
func Resume() {
	pauseMu.Lock()
	defer pauseMu.Unlock()
	paused = false
	log.Println("polling resumed")
}

// IsPaused returns whether polling is paused.
func IsPaused() bool {
	pauseMu.RLock()
	defer pauseMu.RUnlock()
	return paused
}

func Start(ctx context.Context, wg *sync.WaitGroup) error {
	doPollingCh = make(chan string, maxPolling)
	wg.Add(1)
	go pollingBackend(ctx, wg)
	return nil
}

func GetAutoPollings(n *datastore.NodeEnt, pt *datastore.PollingTemplateEnt) []*datastore.PollingEnt {
	switch pt.Type {
	case "snmp":
		if pt.AutoParam == "ifIndex" {
			return getAutoSnmpIFPollings(n, pt)
		}
		return getAutoSnmpPollings(n, pt)
	case "env":
		return getAutoEnvPollings(n, pt)
	default:
		log.Printf("polling not supported type=%s", pt.Type)
	}
	return nil
}

func enqueuePolling(id string) {
	if doPollingCh == nil {
		return
	}
	select {
	case doPollingCh <- id:
	default:
	}
}

// StopPollingSubscription stops active push subscriptions (gNMI/MQTT) associated with pe.
func StopPollingSubscription(pe *datastore.PollingEnt) {
	if pe == nil {
		return
	}
	if pe.Type == "gnmi" && pe.Mode == "subscribe" {
		GNMIStopSubscription(pe.ID)
		time.Sleep(time.Millisecond * 20)
	}
	if pe.Type == "mqtt" && (pe.Mode == "subscribe" || pe.Mode == "") {
		MqttStopSubscription(pe.ID)
		time.Sleep(time.Millisecond * 20)
	}
}

// PollNow triggers immediate re-evaluation of a single polling entry by ID.
func PollNow(id string) bool {
	pe := datastore.GetPolling(id)
	if pe == nil {
		return false
	}
	n := datastore.GetNode(pe.NodeID)
	nodeName := ""
	if n != nil {
		nodeName = n.Name
		n.State = "unknown"
	}
	pe.State = "unknown"
	pe.NextTime = 0
	datastore.AddEventLog(&datastore.EventLogEnt{
		Type:     "user",
		Level:    "info",
		NodeID:   pe.NodeID,
		NodeName: nodeName,
		Event:    i18n.Trans("re check polling:") + pe.Name,
	})
	if pe.Type == "gnmi" && pe.Mode == "subscribe" {
		GNMIStopSubscription(pe.ID)
		time.Sleep(time.Millisecond * 20)
	}
	if pe.Type == "mqtt" && pe.Mode == "subscribe" {
		MqttStopSubscription(pe.ID)
		time.Sleep(time.Millisecond * 20)
	}
	_ = datastore.UpdatePolling(pe, false)
	if n != nil {
		datastore.SetNodeStateChanged(n.ID)
	}
	enqueuePolling(pe.ID)
	return true
}

func PollNowNode(nodeID string) {
	n := datastore.GetNode(nodeID)
	if n == nil {
		return
	}
	n.State = "unknown"
	datastore.ForEachPollings(func(pe *datastore.PollingEnt) bool {
		if pe.NodeID == nodeID && pe.State != "normal" && pe.Level != "off" {
			pe.State = "unknown"
			pe.NextTime = 0
			datastore.AddEventLog(&datastore.EventLogEnt{
				Type:     "user",
				Level:    "info",
				NodeID:   pe.NodeID,
				NodeName: n.Name,
				Event:    i18n.Trans("re check polling:") + pe.Name,
			})
			if pe.Type == "gnmi" && pe.Mode == "subscribe" {
				GNMIStopSubscription(pe.ID)
				time.Sleep(time.Millisecond * 20)
			}
			if pe.Type == "mqtt" && pe.Mode == "subscribe" {
				MqttStopSubscription(pe.ID)
				time.Sleep(time.Millisecond * 20)
			}
			datastore.UpdatePolling(pe, false)
			enqueuePolling(pe.ID)
		}
		return true
	})
	datastore.SetNodeStateChanged(n.ID)
}

func CheckAllPoll() {
	datastore.ForEachPollings(func(pe *datastore.PollingEnt) bool {
		if pe.State != "normal" && pe.Level != "off" {
			pe.State = "unknown"
			pe.NextTime = 0
			n := datastore.GetNode(pe.NodeID)
			if n == nil {
				return true
			}
			n.State = "unknown"
			datastore.AddEventLog(&datastore.EventLogEnt{
				Type:     "user",
				Level:    "info",
				NodeID:   pe.NodeID,
				NodeName: n.Name,
				Event:    i18n.Trans("re check polling:") + pe.Name,
			})
			datastore.SetNodeStateChanged(n.ID)
			if pe.Type == "gnmi" && pe.Mode == "subscribe" {
				GNMIStopSubscription(pe.ID)
				time.Sleep(time.Millisecond * 20)
			}
			if pe.Type == "mqtt" && pe.Mode == "subscribe" {
				MqttStopSubscription(pe.ID)
				time.Sleep(time.Millisecond * 20)
			}
			datastore.UpdatePolling(pe, false)
			enqueuePolling(pe.ID)
		}
		return true
	})
}

// pollingBackend :  ポーリングのバックグランド処理
func pollingBackend(ctx context.Context, wg *sync.WaitGroup) {
	log.Println("start polling")
	defer wg.Done()
	time.Sleep(time.Millisecond * 100)
	timer := time.NewTicker(time.Second * 5)
	for {
		select {
		case <-ctx.Done():
			gNMIStopAllSubscription()
			mqttStopAllSubscription()
			stopPolling = true
			log.Println("stop polling")
			return
		case <-timer.C:
			if IsPaused() {
				continue
			}
			if !checkingPolling {
				go checkPolling()
			} else {
				log.Println("skip polling check")
			}
		case id := <-doPollingCh:
			if IsPaused() {
				continue
			}
			pe := datastore.GetPolling(id)
			if pe != nil && pe.NextTime <= time.Now().UnixNano() {
				if _, busy := busyPollings.Load(id); !busy {
					busyPollings.Store(id, pe)
					go doPolling(pe)
				}
			}
		}
	}
}

func checkPolling() {
	checkingPolling = true
	defer func() {
		checkingPolling = false
	}()
	now := time.Now().UnixNano()
	list := []*datastore.PollingEnt{}
	total := 0
	st := time.Now()
	datastore.ForEachPollings(func(p *datastore.PollingEnt) bool {
		if p.Level != "off" && p.NextTime <= now {
			if _, busy := busyPollings.Load(p.ID); !busy {
				list = append(list, p)
			}
			total++
		}
		return true
	})
	if len(list) < 1 {
		return
	}
	log.Printf("check polling len=%d total=%d NumGoroutine=%d dur=%v", len(list), total, runtime.NumGoroutine(), time.Since(st))
	sort.Slice(list, func(i, j int) bool {
		return list[i].NextTime < list[j].NextTime
	})
	for i := 0; i < len(list) && i < maxPolling; i++ {
		doPollingCh <- list[i].ID
	}
}

func doPolling(pe *datastore.PollingEnt) {
	defer func() {
		busyPollings.Delete(pe.ID)
		pe.NextTime = time.Now().UnixNano() + (int64(pe.PollInt) * 1000 * 1000 * 1000)
	}()
	oldState := pe.State
	switch pe.Type {
	case "ping":
		doPollingPing(pe)
	case "snmp":
		doPollingSnmp(pe)
	case "tcp":
		doPollingTCP(pe)
	case "http":
		doPollingHTTP(pe)
	case "tls":
		doPollingTLS(pe)
	case "dns":
		doPollingDNS(pe)
	case "ntp":
		doPollingNTP(pe)
	case "syslog":
		doPollingSyslog(pe)
	case "trap":
		doPollingTrap(pe)
	case "netflow":
		doPollingNetFlow(pe)
	case "arplog":
		doPollingArpLog(pe)
	case "cmd":
		doPollingCmd(pe)
	case "ssh":
		doPollingSSH(pe)
	case "twsnmp":
		doPollingTWSNMP(pe)
	case "lxi":
		doPollingLxi(pe)
	case "gnmi":
		if !doPollingGNMI(pe) {
			return
		}
	case "twlogeye":
		if !doPollingTwLogEye(pe) {
			return
		}
	case "pihole":
		docPollingPiHole(pe)
	case "monitor":
		if !doPollingMonitor(pe) {
			return
		}
	case "mqtt":
		if !doPollingMqtt(pe) {
			return
		}
	case "email":
		doPollingEMail(pe)
	case "stun":
		doPollingSTUN(pe)
	case "otel":
		doPollingOTel(pe)
	case "env":
		doPollingEnv(pe)
	}
	datastore.UpdatePolling(pe, false)
	if pe.LogMode == datastore.LogModeAlways || pe.LogMode == datastore.LogModeAI || (pe.LogMode == datastore.LogModeOnChange && oldState != pe.State) {
		if err := datastore.AddPollingLog(pe); err != nil {
			log.Printf("add polling log err=%v %#v", err, pe)
		}
	}
	if pe.MqttURL != "" {
		mqttPublishPollingResult(pe)
	}
}

func setPollingState(pe *datastore.PollingEnt, newState string) {
	sendEvent := false
	oldState := pe.State
	var downtimeSec int64 = 0
	if v, ok := pe.Result["_level"]; ok {
		if l, ok := v.(string); ok {
			log.Printf("setPollingState set level from JavaScript %s to %s", newState, l)
			newState = l
		}
		delete(pe.Result, "_level")
	}
	var summaryStr string
	if v, ok := pe.Result["_summary"]; ok {
		if s, ok := v.(string); ok {
			summaryStr = s
		}
		delete(pe.Result, "_summary")
	}
	now := time.Now().UnixNano()
	switch newState {
	case "normal":
		delete(pe.Result, "error")
		if pe.State != "normal" && pe.State != "repair" {
			if pe.RepairTolerance > 0 && pe.State != "unknown" &&
				pe.Type != "syslog" && pe.Type != "trap" &&
				pe.Type != "arplog" {
				if pe.PendingState != "normal" || pe.PendingSince == 0 {
					pe.PendingState = "normal"
					pe.PendingSince = now
				}
				if now-pe.PendingSince >= int64(pe.RepairTolerance)*int64(time.Second) {
					pe.State = "repair"
					pe.PendingState = ""
					pe.PendingSince = 0
					if pe.FailTime > 0 {
						downtimeSec = (now - pe.FailTime) / (1000 * 1000 * 1000)
						if downtimeSec < 0 {
							downtimeSec = 0
						}
						pe.FailTime = 0
					}
					sendEvent = true
				}
			} else {
				pe.PendingState = ""
				pe.PendingSince = 0
				if pe.State == "unknown" ||
					pe.Type == "syslog" || pe.Type == "trap" ||
					pe.Type == "arplog" {
					pe.State = "normal"
				} else {
					pe.State = "repair"
					if pe.FailTime > 0 {
						downtimeSec = (now - pe.FailTime) / (1000 * 1000 * 1000)
						if downtimeSec < 0 {
							downtimeSec = 0
						}
						pe.FailTime = 0
					}
				}
				sendEvent = true
			}
		} else {
			pe.PendingState = ""
			pe.PendingSince = 0
		}
	case "unknown":
		pe.PendingState = ""
		pe.PendingSince = 0
		if pe.State != "unknown" {
			pe.State = "unknown"
			sendEvent = true
		}
	default:
		if pe.State != newState {
			isNormalOrUnknown := pe.State == "normal" || pe.State == "repair" || pe.State == "unknown"
			if pe.FailTolerance > 0 && isNormalOrUnknown &&
				pe.Type != "syslog" && pe.Type != "trap" &&
				pe.Type != "arplog" {
				if pe.PendingState != newState || pe.PendingSince == 0 {
					pe.PendingState = newState
					pe.PendingSince = now
				}
				if now-pe.PendingSince >= int64(pe.FailTolerance)*int64(time.Second) {
					pe.FailTime = now
					pe.State = newState
					pe.PendingState = ""
					pe.PendingSince = 0
					sendEvent = true
				}
			} else {
				pe.PendingState = ""
				pe.PendingSince = 0
				if isNormalOrUnknown || pe.FailTime == 0 {
					pe.FailTime = now
				}
				pe.State = newState
				sendEvent = true
			}
		} else {
			pe.PendingState = ""
			pe.PendingSince = 0
		}
	}
	if sendEvent {
		nodeName := "unknown"
		if n := datastore.GetNode(pe.NodeID); n != nil {
			nodeName = n.Name
		}
		datastore.SetNodeStateChanged(pe.NodeID)
		eventMsg := fmt.Sprintf(i18n.Trans("Change polling state:%s(%s)"), pe.Name, pe.Type)
		if summaryStr != "" {
			eventMsg += fmt.Sprintf(" [%s]", summaryStr)
		}
		if pe.State == "repair" && downtimeSec > 0 {
			eventMsg += fmt.Sprintf(" [%s: %s]", i18n.Trans("Downtime"), formatDowntime(downtimeSec))
		}
		l := &datastore.EventLogEnt{
			Type:      "polling",
			Level:     pe.State,
			NodeID:    pe.NodeID,
			NodeName:  nodeName,
			LastLevel: oldState,
			Event:     eventMsg,
			Downtime:  downtimeSec,
		}
		datastore.AddEventLog(l)
		go doAction(pe)
	}
}

func formatDowntime(sec int64) string {
	if sec < 60 {
		return fmt.Sprintf("%ds", sec)
	}
	m := sec / 60
	s := sec % 60
	if m < 60 {
		if s > 0 {
			return fmt.Sprintf("%dm %ds", m, s)
		}
		return fmt.Sprintf("%dm", m)
	}
	h := m / 60
	m = m % 60
	if h < 24 {
		if m > 0 {
			return fmt.Sprintf("%dh %dm", h, m)
		}
		return fmt.Sprintf("%dh", h)
	}
	d := h / 24
	h = h % 24
	if h > 0 {
		return fmt.Sprintf("%dd %dh", d, h)
	}
	return fmt.Sprintf("%dd", d)
}

func doAction(pe *datastore.PollingEnt) {
	if pe.State == "unknown" {
		return
	}
	action := pe.FailAction
	if pe.State == "repair" || pe.State == "normal" {
		action = pe.RepairAction
	}
	if action == "" {
		return
	}
	for _, a := range strings.Split(action, "\n") {
		a = strings.TrimSpace(a)
		al := strings.Split(a, " ")
		if !doOneAction(al, pe) {
			// アクションをwaitの条件で途中で終了できる
			break
		}
	}
}

type webhookEnt struct {
	Time    string         `json:"Time"`
	Node    string         `json:"Node"`
	Polling string         `json:"Polling"`
	State   string         `json:"State"`
	Results map[string]any `json:"Results"`
}

func doOneAction(alin []string, pe *datastore.PollingEnt) bool {
	al := []string{}
	for _, a := range alin {
		if a != "" {
			al = append(al, a)
		}
	}
	if len(al) < 2 {
		return true
	}
	log.Printf("doOneAction %v", al)
	switch al[0] {
	case "wol":
		{
			mac := al[1]
			if n := datastore.FindNodeFromName(al[1]); n != nil {
				mac = n.MAC
			} else if n := datastore.FindNodeFromIP(al[1]); n != nil {
				mac = n.MAC
			}
			if strings.Contains(mac, ":") {
				wol.SendWakeOnLanPacket(mac)
			}
		}
	case "mail":
		{
			subject := al[1]
			body := subject
			if len(al) > 2 {
				body = strings.Join(al[2:], " ")
			}
			if subject != "" {
				notify.SendMail(subject, body)
			}
		}
	case "wait":
		{
			if to, err := strconv.Atoi(al[1]); err == nil {
				node := ""
				state := ""
				if len(al) > 3 {
					node = al[2]
					state = al[3]
				}
				if !doWait(to, node, state) {
					return false
				}
			}
		}
	case "cmd":
		doActionCmd(al[1:])
	case "webhook":
		{
			if n := datastore.GetNode(pe.NodeID); n != nil {
				payload := webhookEnt{
					Time:    time.Unix(0, pe.LastTime).Format(time.RFC3339),
					State:   pe.State,
					Polling: pe.Name,
					Node:    n.Name,
					Results: pe.Result,
				}
				if j, err := json.Marshal(&payload); err == nil {
					notify.PostWebhook(al[1], j)
				} else {
					log.Printf("polling wbhook json err=%v", err)
				}
			} else {
				log.Printf("polling webhook node not found id=%s", pe.NodeID)
			}
		}
	case "mqtt":
		doNotifyToMQTT(al[1:])
	}
	return true
}

func doWait(to int, node, state string) bool {
	for i := 0; i < to && !stopPolling; i++ {
		if node != "" {
			if n := datastore.FindNodeFromName(node); n != nil {
				if state == "up" && (n.State == "normal" || n.State == "repair") {
					return false
				} else if state == "down" && (n.State == "low" || n.State == "high" || n.State == "warn") {
					return false
				}
			}
		}
		time.Sleep(time.Second)
	}
	return true
}

func doActionCmd(cl []string) {
	tio := &timeout.Timeout{
		Duration:  30 * time.Second,
		KillAfter: 5 * time.Second,
	}
	if filepath.Ext(cl[0]) == ".sh" {
		cl[0] = filepath.Join(datastore.GetDataStorePath(), "cmd", filepath.Base(cl[0]))
		// #nosec G204
		tio.Cmd = cmd.GetCmd("/bin/sh", cl)
	} else {
		exe := filepath.Join(datastore.GetDataStorePath(), "cmd", filepath.Base(cl[0]))
		if len(cl) == 1 {
			// #nosec G204
			tio.Cmd = cmd.GetCmd(exe, nil)
		} else {
			// #nosec G204
			tio.Cmd = cmd.GetCmd(exe, cl[1:])
		}
	}
	if _, _, _, err := tio.Run(); err != nil {
		log.Printf("doActionCmd err=%v", err)
	}
}

func setPollingError(s string, pe *datastore.PollingEnt, err error) {
	pe.Result["error"] = fmt.Sprintf("%s err=%v", s, err)
	setPollingState(pe, "unknown")
}

func hasSameNamePolling(nodeID, name string) bool {
	r := false
	datastore.ForEachPollings(func(p *datastore.PollingEnt) bool {
		if p.NodeID == nodeID && p.Name == name {
			r = true
			return false
		}
		return true
	})
	return r
}

func setVMFuncAndValues(pe *datastore.PollingEnt, vm *otto.Otto) {
	vm.Set("setResult", func(call otto.FunctionCall) otto.Value {
		if call.Argument(0).IsString() {
			n := call.Argument(0).String()
			if call.Argument(1).IsNumber() {
				if v, err := call.Argument(1).ToFloat(); err == nil {
					pe.Result[n] = v
				}
			} else if call.Argument(1).IsString() {
				pe.Result[n] = call.Argument(1).String()
			} else if call.Argument(1).IsBoolean() {
				if v, err := call.Argument(1).ToBoolean(); err == nil && v {
					pe.Result[n] = float64(1)
				} else {
					pe.Result[n] = float64(0)
				}
			}
		}
		return otto.Value{}
	})
	vm.Set("getResult", func(call otto.FunctionCall) otto.Value {
		if call.Argument(0).IsString() {
			k := call.Argument(0).String()
			if v, ok := pe.Result[k]; ok {
				if ov, err := otto.ToValue(v); err == nil {
					return ov
				}
			}
		}
		return otto.UndefinedValue()
	})
	vm.Set("setLevel", func(call otto.FunctionCall) otto.Value {
		if call.Argument(0).IsString() {
			level := call.Argument(0).String()
			pe.Result["_level"] = level
		}
		return otto.Value{}
	})
	if len(pe.Result) > 0 {
		for k, v := range pe.Result {
			if k != "error" {
				vm.Set(k+"_last", v)
			}
		}
	}
	vm.Set("iterval", pe.PollInt)
}

func updatePolling(pe *datastore.PollingEnt, oldState string) {
	datastore.UpdatePolling(pe, false)
	if pe.LogMode == datastore.LogModeAlways || pe.LogMode == datastore.LogModeAI || (pe.LogMode == datastore.LogModeOnChange && oldState != pe.State) {
		if err := datastore.AddPollingLog(pe); err != nil {
			log.Printf("add polling log err=%v %#v", err, pe)
		}
	}
	if pe.MqttURL != "" {
		mqttPublishPollingResult(pe)
	}
}

func doNotifyToMQTT(p []string) {
	if len(p) < 3 {
		log.Printf("doNotifyToMQTT missing params %+v", p)
		return
	}
	name := datastore.MapConf.MapName
	if name == "" {
		var err error
		name, err = os.Hostname()
		if err != nil {
			name = "unknown"
			log.Printf("failed to get hostname: %v", err)
		}
	}
	opts := mqtt.NewClientOptions()
	opts.AddBroker(p[0])
	opts.SetClientID("TWSNMP_FK_" + name)

	client := mqtt.NewClient(opts)
	token := client.Connect()
	token.Wait()
	if token.Error() != nil {
		log.Println(token.Error())
		return
	}
	defer client.Disconnect(250)
	token = client.Publish(p[1], 1, false, strings.Join(p[2:], " "))
	token.Wait()
	if token.Error() != nil {
		log.Println(token.Error())
		return
	}
}

func mqttPublishPollingResult(pe *datastore.PollingEnt) {
	if pe.MqttTopic == "" {
		log.Println("mqttPublishPollingResult missing MQTT topic")
		return
	}
	data := make(map[string]interface{})
	if pe.MqttCols != "" {
		for _, k := range strings.Split(pe.MqttCols, ",") {
			switch k {
			case "state":
				data["state"] = pe.State
			default:
				if v, ok := pe.Result[k]; ok {
					data[k] = v
				}
			}
		}
	} else {
		data["state"] = pe.State
		for k, v := range pe.Result {
			switch k {
			case "payload":
			case "error":
			case "lastTime":
			default:
				data[k] = v
			}
		}
	}
	j, err := json.Marshal(&data)
	if err != nil {
		log.Println(err)
		return
	}
	opts := mqtt.NewClientOptions()
	opts.AddBroker(pe.MqttURL)
	opts.SetClientID("TWSNMP_FK_Polling_" + pe.ID)

	client := mqtt.NewClient(opts)
	token := client.Connect()
	token.Wait()
	if token.Error() != nil {
		log.Println(token.Error())
		return
	}
	defer client.Disconnect(250)

	token = client.Publish(pe.MqttTopic, 1, false, string(j))
	token.Wait()
	if token.Error() != nil {
		log.Println(token.Error())
		return
	}
}
