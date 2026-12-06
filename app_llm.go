package main

import (
	"encoding/json"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"github.com/tmc/langchaingo/llms"

	"github.com/twsnmp/twsnmpfk/datastore"
	"github.com/twsnmp/twsnmpfk/i18n"
)

type LLMResp struct {
	Results string `json:"Results"`
	Error   string `json:"Error"`
}

type LLMMIBSearchResp struct {
	ObjectName string `json:"ObjectName"`
	OID        string `json:"OID"`
	Error      string `json:"Error"`
}

func (a *App) LLMMIBSearch(prompt string) *LLMMIBSearchResp {
	r := new(LLMMIBSearchResp)
	ctx := a.ctx
	llm, err := datastore.GetLLM(ctx)
	if err != nil {
		log.Printf("LLMMIBSearch err=%v", err)
		r.Error = err.Error()
		return r
	}
	system := `You are an expert on SNMP MIBs. Fulfill the requests entered by the user. Please provide the object name and OID of the SNMP MIB.
Please be sure to answer only the object name and OID in the following format. No need for extra explanation.
Object name,OID`
	if i18n.GetLang() == "ja" {
		system = `あなたはSNMPのMIBに関する専門家です。ユーザーの入力した要望を満たす。SNMPのMIBのオブジェクト名とOIDを答えてください。
必ずオブジェクト名とOIDのみを以下の形式で回答してください。余計な解説は不要です。
オブジェクト名,OID
`
	}
	history := []llms.MessageContent{
		llms.TextParts(llms.ChatMessageTypeSystem, system),
		llms.TextParts(llms.ChatMessageTypeHuman, prompt),
	}
	resp, err := llm.GenerateContent(ctx, history)
	if err != nil {
		log.Printf("LLMMIBSearch err=%v", err)
		r.Error = err.Error()
		return r
	}
	if len(resp.Choices) < 1 {
		r.Error = "no response from LLM"
		return r
	}
	res := strings.TrimSpace(resp.Choices[0].Content)
	res = strings.TrimPrefix(res, "```")
	res = strings.TrimSuffix(res, "```")
	res = strings.TrimSpace(res)
	if a := strings.SplitN(res, ",", 2); len(a) == 2 {
		r.ObjectName = strings.TrimSpace(a[0])
		r.OID = strings.TrimSpace(a[1])
	} else {
		r.Error = resp.Choices[0].Content
	}
	return r
}

func (a *App) LLMAskMIB(prompt string) *LLMResp {
	system := `You are an expert on SNMP MIBs.
Please explain the SNMP acquisition results entered by the user.`
	if i18n.GetLang() == "ja" {
		system = `あなたはSNMPのMIBに関する専門家です。
ユーザーの入力したSNMPの取得結果について解説してください。`
	}
	return a.llmAsk(prompt, system)
}

func (a *App) LLMAskLog(prompt string) *LLMResp {
	system := `You are an expert in log analysis.
Please explain the log input by the user.`
	if i18n.GetLang() == "ja" {
		system = `あなたはログ分析に関する専門家です。
ユーザーの入力したログについて解説してください。`
	}
	return a.llmAsk(prompt, system)
}

func formatPollingResultForLLM(res map[string]interface{}) string {
	if len(res) == 0 {
		return "{}"
	}
	formatted := make([]string, 0, len(res))
	for k, v := range res {
		vf, isNum := toFloat64(v)
		if isNum {
			switch k {
			case "rtt", "response_time":
				ms := vf / 1000000.0
				formatted = append(formatted, fmt.Sprintf("%s: %.2f ms (%v ns)", k, ms, v))
			case "speed":
				formatted = append(formatted, fmt.Sprintf("%s: %.2f Mbps", k, vf))
			case "days":
				formatted = append(formatted, fmt.Sprintf("%s: %.0f days", k, vf))
			case "pressure", "pressure_msl", "pressure_diff_3h":
				formatted = append(formatted, fmt.Sprintf("%s: %.1f hPa", k, vf))
			case "temp":
				formatted = append(formatted, fmt.Sprintf("%s: %.1f C", k, vf))
			case "humidity":
				formatted = append(formatted, fmt.Sprintf("%s: %.1f %%", k, vf))
			case "distance_km", "nearest_km", "depth_km":
				formatted = append(formatted, fmt.Sprintf("%s: %.1f km", k, vf))
			case "cape":
				formatted = append(formatted, fmt.Sprintf("%s: %.0f J/kg", k, vf))
			case "wind", "wind_gust":
				formatted = append(formatted, fmt.Sprintf("%s: %.1f m/s", k, vf))
			case "xray_flux":
				formatted = append(formatted, fmt.Sprintf("%s: %.2e W/m^2", k, vf))
			default:
				formatted = append(formatted, fmt.Sprintf("%s: %v", k, v))
			}
		} else {
			formatted = append(formatted, fmt.Sprintf("%s: %v", k, v))
		}
	}
	return "{" + strings.Join(formatted, ", ") + "}"
}

func toFloat64(v interface{}) (float64, bool) {
	switch val := v.(type) {
	case float64:
		return val, true
	case float32:
		return float64(val), true
	case int64:
		return float64(val), true
	case int:
		return float64(val), true
	case json.Number:
		f, err := val.Float64()
		return f, err == nil
	}
	return 0, false
}

func (a *App) LLMDiagnoseNode(nodeID string) *LLMResp {
	n := datastore.GetNode(nodeID)
	if n == nil {
		return &LLMResp{Error: "node not found"}
	}

	var sb strings.Builder

	// 1. ノード情報（パスワードなどの認証情報は除外）
	sb.WriteString("# Node Information\n")
	sb.WriteString(fmt.Sprintf("- Name: %s\n", n.Name))
	sb.WriteString(fmt.Sprintf("- State: %s\n", n.State))
	sb.WriteString(fmt.Sprintf("- IP Address: %s\n", n.IP))
	sb.WriteString(fmt.Sprintf("- MAC Address: %s\n", n.MAC))
	sb.WriteString(fmt.Sprintf("- Vendor: %s\n", n.Vendor))
	if n.Descr != "" {
		sb.WriteString(fmt.Sprintf("- Description: %s\n", n.Descr))
	}
	if n.Loc != "" {
		sb.WriteString(fmt.Sprintf("- Location: %s\n", n.Loc))
	}
	if n.URL != "" {
		sb.WriteString(fmt.Sprintf("- URL: %s\n", n.URL))
	}
	sb.WriteString(fmt.Sprintf("- SNMP Mode: %s\n", n.SnmpMode))
	if n.SnmpPort > 0 {
		sb.WriteString(fmt.Sprintf("- SNMP Port: %d\n", n.SnmpPort))
	}
	if n.AddrMode != "" {
		sb.WriteString(fmt.Sprintf("- Addr Mode: %s\n", n.AddrMode))
	}

	// 2. ポーリング情報および直近のポーリングログ
	sb.WriteString("\n# Polling Information & Recent Logs\n")
	pollings := []datastore.PollingEnt{}
	datastore.ForEachPollings(func(p *datastore.PollingEnt) bool {
		if p.NodeID == nodeID {
			pollings = append(pollings, *p)
		}
		return true
	})

	if len(pollings) == 0 {
		sb.WriteString("No pollings configured for this node.\n")
	} else {
		for _, p := range pollings {
			sb.WriteString(fmt.Sprintf("## Polling: %s (Type: %s, Mode: %s, State: %s)\n", p.Name, p.Type, p.Mode, p.State))
			sb.WriteString(fmt.Sprintf("- Poll Interval: %d sec, Level: %s\n", p.PollInt, p.Level))
			if p.Params != "" {
				sb.WriteString(fmt.Sprintf("- Params: %s\n", p.Params))
			}
			if p.Filter != "" {
				sb.WriteString(fmt.Sprintf("- Filter: %s\n", p.Filter))
			}
			sb.WriteString("- Recent Polling Logs:\n")
			logs := datastore.GetAllPollingLog(p.ID)
			if len(logs) == 0 {
				sb.WriteString("  - No polling log available\n")
			} else {
				count := 0
				for i := len(logs) - 1; i >= 0 && count < 5; i-- {
					l := logs[i]
					tStr := time.Unix(0, l.Time).Format(time.RFC3339)
					sb.WriteString(fmt.Sprintf("  - %s | State: %s | Result: %s\n", tStr, l.State, formatPollingResultForLLM(l.Result)))
					count++
				}
			}
		}
	}

	// 3. ノードに関連した syslog, snmptrap, arp ログ
	sb.WriteString("\n# Related Logs\n")

	// 3a. Syslog (過去24時間、最大30件)
	sb.WriteString("## Recent Syslog\n")
	st24 := time.Now().Add(-24 * time.Hour).UnixNano()
	etNow := time.Now().UnixNano()
	syslogCount := 0
	datastore.ForEachSyslog(st24, etNow, func(l *datastore.SyslogEnt) bool {
		if (n.IP != "" && strings.Contains(l.Host, n.IP)) || (n.Name != "" && strings.Contains(l.Host, n.Name)) {
			tStr := time.Unix(0, l.Time).Format(time.RFC3339)
			sb.WriteString(fmt.Sprintf("- %s [Facility: %d, Severity: %d, Tag: %s] Host: %s, Message: %s\n",
				tStr, l.Facility, l.Severity, l.Tag, l.Host, l.Message))
			syslogCount++
			if syslogCount >= 30 {
				return false
			}
		}
		return true
	})
	if syslogCount == 0 {
		sb.WriteString("No recent Syslog entries found.\n")
	}

	// 3b. SNMP Trap (過去24時間、最大30件)
	sb.WriteString("\n## Recent SNMP Traps\n")
	trapCount := 0
	datastore.ForEachTraps(st24, etNow, func(l *datastore.TrapEnt) bool {
		if n.IP != "" && strings.Contains(l.FromAddress, n.IP) {
			tStr := time.Unix(0, l.Time).Format(time.RFC3339)
			sb.WriteString(fmt.Sprintf("- %s [From: %s, Type: %s] Variables: %v\n",
				tStr, l.FromAddress, l.TrapType, l.Variables))
			trapCount++
			if trapCount >= 30 {
				return false
			}
		}
		return true
	})
	if trapCount == 0 {
		sb.WriteString("No recent SNMP Traps found.\n")
	}

	// 3c. ARP Logs (最大30件)
	sb.WriteString("\n## Recent ARP Logs\n")
	arpCount := 0
	datastore.ForEachLastArpLogs(func(l *datastore.ArpLogEnt) bool {
		if (n.IP != "" && l.IP == n.IP) || (n.MAC != "" && (l.NewMAC == n.MAC || l.OldMAC == n.MAC)) {
			tStr := time.Unix(0, l.Time).Format(time.RFC3339)
			sb.WriteString(fmt.Sprintf("- %s [State: %s] IP: %s, NewMAC: %s, OldMAC: %s\n",
				tStr, l.State, l.IP, l.NewMAC, l.OldMAC))
			arpCount++
			if arpCount >= 30 {
				return false
			}
		}
		return true
	})
	if arpCount == 0 {
		sb.WriteString("No recent ARP logs found.\n")
	}

	system := `You are an expert in network and system management.
Please analyze the provided node's information, polling statuses, polling logs (where 'rtt' and 'response_time' are converted to ms), and related logs.
Diagnose the overall status, highlight any anomalies or risks, and provide recommended troubleshooting or optimization actions.`
	if i18n.GetLang() == "ja" {
		system = `あなたはネットワークおよびシステム管理の専門家です。
提示されたノードの基本情報、ポーリング状態・ログ（※rtt/response_timeはミリ秒[ms]単位を付記）、および関連ログ（Syslog, SNMP Trap, ARP）を分析し、
1. ノードの現在の状態・健全性の要約
2. 検出された問題点・異常・リスクの評価
3. 推奨される対策・具体的なアクション
を日本語で分かりやすく診断・回答してください。`
	}

	return a.llmAsk(sb.String(), system)
}

func (a *App) LLMAnalyzeEventLog(l datastore.EventLogEnt) *LLMResp {
	var sb strings.Builder

	// (1) イベントログの内容
	sb.WriteString("# Target Event Log\n")
	sb.WriteString(fmt.Sprintf("- Time: %s\n", time.Unix(0, l.Time).Format(time.RFC3339)))
	sb.WriteString(fmt.Sprintf("- Level: %s\n", l.Level))
	if l.LastLevel != "" {
		sb.WriteString(fmt.Sprintf("- Last Level: %s\n", l.LastLevel))
	}
	sb.WriteString(fmt.Sprintf("- Type: %s\n", l.Type))
	if l.NodeName != "" {
		sb.WriteString(fmt.Sprintf("- Node Name: %s\n", l.NodeName))
	}
	if l.NodeID != "" {
		sb.WriteString(fmt.Sprintf("- Node ID: %s\n", l.NodeID))
	}
	sb.WriteString(fmt.Sprintf("- Event: %s\n", l.Event))

	var system string
	lang := i18n.GetLang()

	switch l.Type {
	case "user":
		// ユーザー操作イベント
		if lang == "ja" {
			system = `あなたはシステム運用およびセキュリティ管理の専門家です。
ユーザーによって実行された操作・設定変更イベントログを分析し、
1. 実行された操作の目的・内容の要約
2. システムや設定、対象ノードへの影響評価
3. 運用・セキュリティ上の確認事項や注意点
を日本語で分かりやすく解説・回答してください。`
		} else {
			system = `You are an expert in system operations and security management.
Please analyze the user operation / configuration change event log provided and explain:
1. Summary of the user action and its intent
2. Evaluation of impact on the system, settings, or target components
3. Operational or security precautions to verify`
		}

		// ノード特定（もしノードに関連するユーザー操作の場合）
		var n *datastore.NodeEnt
		if l.NodeID != "" {
			n = datastore.GetNode(l.NodeID)
		}
		if n == nil && l.NodeName != "" {
			datastore.ForEachNodes(func(node *datastore.NodeEnt) bool {
				if node.Name == l.NodeName {
					n = node
					return false
				}
				return true
			})
		}
		if n != nil {
			sb.WriteString("\n# Associated Node Information\n")
			sb.WriteString(fmt.Sprintf("- Name: %s\n", n.Name))
			sb.WriteString(fmt.Sprintf("- State: %s\n", n.State))
			sb.WriteString(fmt.Sprintf("- IP Address: %s\n", n.IP))
			if n.Descr != "" {
				sb.WriteString(fmt.Sprintf("- Description: %s\n", n.Descr))
			}
		}

	case "system":
		// システムリソース・本体イベント
		if lang == "ja" {
			system = `あなたはシステムインフラおよびリソース管理の専門家です。
TWSNMP FK本体やシステム全般に関するイベントログ（リソース警告やシステム状態等）を分析し、
1. 発生したシステムイベント・警告の要約と原因
2. システム全体への影響とリスク評価
3. 推奨される対応策（リソース解放、設定見直し、メンテナンス等）
を日本語で分かりやすく解説・回答してください。`
		} else {
			system = `You are an expert in system infrastructure and resource management.
Please analyze the system-level event log (resource alerts, system state, etc.) and explain:
1. Summary and cause of the system event / alert
2. Risk assessment and impact on overall system operation
3. Recommended remediation steps (resource cleanup, configuration tuning, etc.)`
		}

		// 最近のシステムイベントログをいくつか追加してコンテキストを提供する
		sb.WriteString("\n# Recent System Event Logs\n")
		stSys := l.Time - 24*int64(time.Hour)
		etSys := l.Time + 10*int64(time.Minute)
		sysEventCount := 0
		datastore.ForEachEventLog(stSys, etSys, func(el *datastore.EventLogEnt) bool {
			if el.Type == "system" && el.Time != l.Time {
				tStr := time.Unix(0, el.Time).Format(time.RFC3339)
				sb.WriteString(fmt.Sprintf("- %s [Level: %s] %s\n", tStr, el.Level, el.Event))
				sysEventCount++
				if sysEventCount >= 10 {
					return false
				}
			}
			return true
		})
		if sysEventCount == 0 {
			sb.WriteString("No other recent system event logs found.\n")
		}

	case "cert", "cert_monitor":
		// サーバー証明書管理イベント
		if lang == "ja" {
			system = `あなたはTLS/SSLセキュリティおよびサーバー証明書管理の専門家です。
提示されたサーバー証明書監視（Cert Monitor）のイベントログおよび登録されているサーバー証明書の情報を総合的に分析し、
1. 発生した証明書イベント・警告の要約と原因（有効期限切れ、接続エラー、検証失敗等）
2. 影響範囲およびセキュリティ上のリスク評価
3. 推奨される証明書更新・設定修正・対策手順
を日本語で分かりやすく解説・回答してください。`
		} else {
			system = `You are an expert in TLS/SSL security and server certificate management.
Please analyze the provided server certificate monitor event log and certificate status details:
1. Summary and cause of the certificate event / alert (expiration, connection failure, validation error, etc.)
2. Security risk assessment and scope of impact
3. Recommended action plan for certificate renewal or configuration fixes`
		}

		// 登録されているサーバー証明書モニター一覧の情報
		sb.WriteString("\n# Server Certificate Monitor Details\n")
		certCount := 0
		datastore.ForEachCertMonitors(func(c *datastore.CertMonitorEnt) bool {
			matchedTag := ""
			if strings.Contains(l.Event, c.Target) {
				matchedTag = " [Target Match]"
			}
			tNotAfter := time.Unix(c.NotAfter, 0).Format(time.RFC3339)
			tNotBefore := time.Unix(c.NotBefore, 0).Format(time.RFC3339)
			sb.WriteString(fmt.Sprintf("## Certificate Monitor: %s:%d (State: %s)%s\n", c.Target, c.Port, c.State, matchedTag))
			if c.Subject != "" {
				sb.WriteString(fmt.Sprintf("- Subject: %s\n", c.Subject))
			}
			if c.Issuer != "" {
				sb.WriteString(fmt.Sprintf("- Issuer: %s\n", c.Issuer))
			}
			if c.NotBefore > 0 {
				sb.WriteString(fmt.Sprintf("- Valid From: %s\n", tNotBefore))
			}
			if c.NotAfter > 0 {
				sb.WriteString(fmt.Sprintf("- Valid Until (NotAfter): %s\n", tNotAfter))
			}
			if c.SerialNumber != "" {
				sb.WriteString(fmt.Sprintf("- Serial Number: %s\n", c.SerialNumber))
			}
			sb.WriteString(fmt.Sprintf("- TLS Verification: %v\n", c.Verify))
			if c.Error != "" {
				sb.WriteString(fmt.Sprintf("- Error: %s\n", c.Error))
			}
			certCount++
			return true
		})
		if certCount == 0 {
			sb.WriteString("No server certificate monitors configured.\n")
		}

	default:
		// 監視・ポーリング・ノード障害・ログイベント等 (ping, snmp, syslog, trap, http, tls, etc.)
		if lang == "ja" {
			system = `あなたはネットワーク運用、ログ解析、およびシステムトラブルシューティングの専門家です。
提示された対象イベントログの内容、関連ノード情報、関連ポーリング状態・ログ、およびイベント発生時刻前後の関連ログ（Syslog, SNMP Trap）を総合的に分析し、
1. イベントの概要および想定される発生原因
2. 関連コンポーネント・ポーリング・前後ログの状況分析
3. 推奨される確認事項・対策アクション
を日本語で分かりやすく診断・回答してください。`
		} else {
			system = `You are an expert in network operations, log analysis, and system troubleshooting.
Please analyze the provided event log, related node details, polling statuses, polling logs, and nearby Syslog/SNMP Trap logs.
Investigate and explain the following in detail:
1. Summary & Estimated Root Cause of the Event
2. Analysis of Related Components, Pollings, and Nearby Logs
3. Recommended Action Plan & Remediation Steps`
		}

		// ノードの特定
		var n *datastore.NodeEnt
		if l.NodeID != "" {
			n = datastore.GetNode(l.NodeID)
		}
		if n == nil && l.NodeName != "" {
			datastore.ForEachNodes(func(node *datastore.NodeEnt) bool {
				if node.Name == l.NodeName {
					n = node
					return false
				}
				return true
			})
		}

		// 関連ノードの情報（パスワードは除く）
		sb.WriteString("\n# Related Node Information\n")
		if n != nil {
			sb.WriteString(fmt.Sprintf("- Name: %s\n", n.Name))
			sb.WriteString(fmt.Sprintf("- State: %s\n", n.State))
			sb.WriteString(fmt.Sprintf("- IP Address: %s\n", n.IP))
			sb.WriteString(fmt.Sprintf("- MAC Address: %s\n", n.MAC))
			sb.WriteString(fmt.Sprintf("- Vendor: %s\n", n.Vendor))
			if n.Descr != "" {
				sb.WriteString(fmt.Sprintf("- Description: %s\n", n.Descr))
			}
			if n.Loc != "" {
				sb.WriteString(fmt.Sprintf("- Location: %s\n", n.Loc))
			}
			if n.URL != "" {
				sb.WriteString(fmt.Sprintf("- URL: %s\n", n.URL))
			}
			sb.WriteString(fmt.Sprintf("- SNMP Mode: %s\n", n.SnmpMode))
			if n.SnmpPort > 0 {
				sb.WriteString(fmt.Sprintf("- SNMP Port: %d\n", n.SnmpPort))
			}
			if n.AddrMode != "" {
				sb.WriteString(fmt.Sprintf("- Addr Mode: %s\n", n.AddrMode))
			}
		} else {
			sb.WriteString("No associated node information found.\n")
		}

		// 関連ポーリングの情報
		sb.WriteString("\n# Related Polling Information & Recent Logs\n")
		if n != nil {
			pollings := []datastore.PollingEnt{}
			datastore.ForEachPollings(func(p *datastore.PollingEnt) bool {
				if p.NodeID == n.ID {
					pollings = append(pollings, *p)
				}
				return true
			})

			if len(pollings) == 0 {
				sb.WriteString("No pollings configured for this node.\n")
			} else {
				for _, p := range pollings {
					matchedTag := ""
					if strings.EqualFold(p.Type, l.Type) {
						matchedTag = " [Target Type Match]"
					}
					sb.WriteString(fmt.Sprintf("## Polling: %s (Type: %s, Mode: %s, State: %s)%s\n", p.Name, p.Type, p.Mode, p.State, matchedTag))
					sb.WriteString(fmt.Sprintf("- Poll Interval: %d sec, Level: %s\n", p.PollInt, p.Level))
					if p.Params != "" {
						sb.WriteString(fmt.Sprintf("- Params: %s\n", p.Params))
					}
					if p.Filter != "" {
						sb.WriteString(fmt.Sprintf("- Filter: %s\n", p.Filter))
					}
					sb.WriteString("- Recent Polling Logs:\n")
					pLogs := datastore.GetAllPollingLog(p.ID)
					if len(pLogs) == 0 {
						sb.WriteString("  - No polling log available\n")
					} else {
						count := 0
						for i := len(pLogs) - 1; i >= 0 && count < 5; i-- {
							pl := pLogs[i]
							tStr := time.Unix(0, pl.Time).Format(time.RFC3339)
							sb.WriteString(fmt.Sprintf("  - %s | State: %s | Result: %s\n", tStr, pl.State, formatPollingResultForLLM(pl.Result)))
							count++
						}
					}
				}
			}
		} else {
			sb.WriteString("No associated polling information found.\n")
		}

		// 発生時刻に近い関連性のありそうな syslog, snmptrap
		sb.WriteString("\n# Related Logs Near Event Time\n")
		st := l.Time - 30*int64(time.Minute)
		et := l.Time + 10*int64(time.Minute)

		maxSyslog := 30
		maxTrap := 30
		switch l.Type {
		case "syslog":
			maxSyslog = 50
		case "trap", "snmp":
			maxTrap = 50
		}

		// Syslog
		sb.WriteString("## Related Syslog\n")
		syslogCount := 0
		datastore.ForEachSyslog(st, et, func(sl *datastore.SyslogEnt) bool {
			isMatch := false
			if n != nil {
				if (n.IP != "" && strings.Contains(sl.Host, n.IP)) || (n.Name != "" && strings.Contains(sl.Host, n.Name)) {
					isMatch = true
				}
			} else if l.NodeName != "" && strings.Contains(sl.Host, l.NodeName) {
				isMatch = true
			}
			if isMatch {
				tStr := time.Unix(0, sl.Time).Format(time.RFC3339)
				sb.WriteString(fmt.Sprintf("- %s [Facility: %d, Severity: %d, Tag: %s] Host: %s, Message: %s\n",
					tStr, sl.Facility, sl.Severity, sl.Tag, sl.Host, sl.Message))
				syslogCount++
				if syslogCount >= maxSyslog {
					return false
				}
			}
			return true
		})
		if syslogCount == 0 {
			sb.WriteString("No related Syslog entries found near event time.\n")
		}

		// SNMP Trap
		sb.WriteString("\n## Related SNMP Traps\n")
		trapCount := 0
		datastore.ForEachTraps(st, et, func(tr *datastore.TrapEnt) bool {
			isMatch := false
			if n != nil {
				if n.IP != "" && strings.Contains(tr.FromAddress, n.IP) {
					isMatch = true
				}
			}
			if isMatch {
				tStr := time.Unix(0, tr.Time).Format(time.RFC3339)
				sb.WriteString(fmt.Sprintf("- %s [From: %s, Type: %s] Variables: %v\n",
					tStr, tr.FromAddress, tr.TrapType, tr.Variables))
				trapCount++
				if trapCount >= maxTrap {
					return false
				}
			}
			return true
		})
		if trapCount == 0 {
			sb.WriteString("No related SNMP Traps found near event time.\n")
		}
	}

	return a.llmAsk(sb.String(), system)
}

func (a *App) llmAsk(prompt, system string) *LLMResp {
	r := new(LLMResp)
	ctx := a.ctx
	llm, err := datastore.GetLLM(ctx)
	if err != nil {
		log.Printf("llmAsk err=%v", err)
		r.Error = err.Error()
		return r
	}
	history := []llms.MessageContent{
		llms.TextParts(llms.ChatMessageTypeSystem, system),
		llms.TextParts(llms.ChatMessageTypeHuman, prompt),
	}
	resp, err := llm.GenerateContent(ctx, history)
	if err != nil {
		log.Printf("llmAsk err=%v", err)
		r.Error = err.Error()
		return r
	}
	if len(resp.Choices) < 1 {
		r.Error = "no response from LLM"
		return r

	}
	r.Results = resp.Choices[0].Content
	return r
}

type LLMAssistPollingResp struct {
	TemplateID int    `json:"TemplateID"`
	Name       string `json:"Name"`
	Type       string `json:"Type"`
	Mode       string `json:"Mode"`
	Params     string `json:"Params"`
	Filter     string `json:"Filter"`
	Extractor  string `json:"Extractor"`
	Script     string `json:"Script"`
	Level      string `json:"Level"`
	PollInt    int    `json:"PollInt"`
	Timeout    int    `json:"Timeout"`
	Retry      int    `json:"Retry"`
	Advice     string `json:"Advice"`
	Error      string `json:"Error"`
}

func (a *App) LLMAssistPolling(nodeID string, prompt string) *LLMAssistPollingResp {
	r := &LLMAssistPollingResp{
		Level:   "high",
		PollInt: 60,
		Timeout: 3,
		Retry:   1,
	}
	ctx := a.ctx
	llm, err := datastore.GetLLM(ctx)
	if err != nil {
		log.Printf("LLMAssistPolling err=%v", err)
		r.Error = err.Error()
		return r
	}

	templates := a.GetPollingTemplates()
	var tmplSB strings.Builder
	for _, t := range templates {
		tmplSB.WriteString(fmt.Sprintf("- ID: %d, Name: %s, Type: %s, Mode: %s, Descr: %s, Params: %s, Filter: %s, Extractor: %s, Script: %s\n",
			t.ID, t.Name, t.Type, t.Mode, t.Descr, t.Params, t.Filter, t.Extractor, t.Script))
	}

	var nodeInfoSB strings.Builder
	if nodeID != "" {
		if n := datastore.GetNode(nodeID); n != nil {
			nodeInfoSB.WriteString(fmt.Sprintf("Name: %s, IP: %s, Vendor: %s, Descr: %s, SnmpMode: %s, Loc(Lng,Lat): %s\n", n.Name, n.IP, n.Vendor, n.Descr, n.SnmpMode, n.Loc))
		}
	}

	system := `You are an expert network monitoring engineer specialized in TWSNMP FK.
Select the best polling template and native parameters based on the user's intent and target node context.

### CRITICAL TWSNMP FK SCRIPT & EVALUATION RULES:
1. **Script Condition Logic (CRITICAL)**:
   - In TWSNMP FK, the 'Script' expression MUST evaluate to **true when NORMAL / OK**, and **false when ALARM / FAULT**.
   - Example (Ping RTT < 100ms): 'rtt < 100 * 1000 * 1000' (evaluates to true if normal). DO NOT write 'rtt >= 100'!
   - Example (HTTP Status 200): 'code == 200' (evaluates to true if status is 200).
   - Example (CPU < 90%): 'cpu < 90.0' (evaluates to true if CPU is normal).

2. **Variable Names & RTT Units (CRITICAL)**:
   - DO NOT prefix variables with 'stats.'. Use direct top-level variables: 'rtt', 'code', 'status', 'count', 'exitCode', etc.
   - 'rtt' is in **NANOSECONDS (ns)**! (1 ms = 1,000,000 ns).
   - 100ms is written as '100 * 1000 * 1000' or '100000000' ns (or 'rtt / 1000000 < 100').

3. **Native Polling Types**:
   - 'ping': Mode: "", "rtt", or "smoke" (Smokeping mode). For "smoke" mode, Params specifies 'count=N,size=BYTES' (e.g. 'count=10,size=64'). Available script variables: 'rtt'/'avg' (mean response time in ns), 'min', 'max', 'median', 'jitter' (in ns), 'loss' (loss rate %, 0.0-100.0), 'fail', 'count', 'ttl'. Script example: 'loss < 10.0 && avg < 100 * 1000 * 1000'.
   - 'snmp': Mode: "get", "stats", etc. Params: OID or MIB name. Script: e.g. 'hrProcessorLoad < 90.0'.
   - 'http': Mode: "" or "status" or "https". Script: 'code == 200' or 'rtt < 2000 * 1000 * 1000'.
   - 'tls': Mode: "expire". Script: e.g. '30' (days remaining).
   - 'syslog' / 'trap': Filter: Regex pattern. Script: 'count == 0' (0 errors is normal). Params: "" (empty).
   - 'mqtt': Mode: "subscribe". Params: MQTT Broker URL (e.g. "tcp://localhost:1883"). Filter: Topic path. Script: Evaluation script on payload data.
   - 'netflow': Mode: "traffic" or "count". Filter: Address/Protocol filter (e.g. "SrcAddr = 'x.x.x.x' and DstAddr = 'y.y.y.y'"). Params: "" (empty).
   - 'stun': Mode: "ipv4" (default) or "ipv6". Params: STUN server hostname with optional port (e.g. "stun.cloudflare.com:3478", default is "stun.cloudflare.com:3478"). Available script variables: 'ip' (mapped public IP string), 'oldip' (previously observed IP string), 'port' (mapped port uint16), 'host' (reverse DNS hostname), 'local' (local IP:port string), 'rtt' (response time in ns). Script example for IP change detection: 'oldip == "" || oldip == ip'. Script example for latency: 'rtt < 500 * 1000 * 1000'.
   - 'env': Open environmental, disaster, and space weather APIs (no API key needed). Modes:
     * "quake" (P2PQuake / JMA Earthquake): Params: 'source=p2p,max_age=3600' (optional 'lat=...,lon=...,pref=...'). Vars: 'intensity' (0-7), 'max_intensity', 'magnitude', 'distance_km', 'depth_km'. Script example: 'intensity < 3.0'.
     * "liden" (JMA Lightning GeoJSON): Params: 'radius=20,warn_radius=10' (optional 'lat=...,lon=...'). Vars: 'strike_count', 'close_count', 'nearest_km', 'cg_count', 'ic_count'. Script example: 'close_count == 0 && strike_count == 0'.
     * "space" (NOAA SWPC Solar Flare & Kp-index): Params: "". Vars: 'flare_score' (A=0.x, B=1.x, C=2.x, M=3.x, X=4.x+), 'xray_flux', 'kp_index' (0-9), 'g_scale' (0-5). Script example: 'flare_score < 3.0 && kp_index < 5.0'.
     * "weather" (Open-Meteo Barometric Pressure / CAPE / Weather): Params: "" (optional 'lat=...,lon=...'). Vars: 'temp', 'humidity', 'pressure', 'pressure_msl', 'pressure_diff_3h', 'cape', 'wind', 'wind_gust', 'precipitation', 'weather_code'. Script example: 'wind_gust < 15.0 && cape < 1000 && pressure_diff_3h > -5.0'.
   - 'command': Use ONLY when native ping, snmp, http, tls, syslog, mqtt, netflow, stun, env cannot fulfill the goal.

4. **Log Filter Generalization Rule (CRITICAL)**:
   - When generating Filter regex for syslog or trap, DO NOT hardcode exact dynamic values from a single sample log (such as ephemeral source port numbers, process PIDs, timestamps, or random session IDs).
   - Replace variable parts with generic regex patterns (e.g. 'port \d+', '\[\d+\]', or omit them) so future logs with different ports/PIDs can be correctly matched.

5. **Log Polling Params Rule (CRITICAL)**:
   - For syslog, trap, netflow, and sflow log-based pollings, the target node is determined by NodeID binding and log criteria are defined in Filter.
   - Do NOT set source IP addresses or hostnames into Params. Leave Params as an empty string "".

Return ONLY a raw JSON object with the following structure:
{
  "TemplateID": <int, matching template ID or 0>,
  "Name": "<string, polling name>",
  "Type": "<string, native type>",
  "Mode": "<string, mode>",
  "Params": "<string, params>",
  "Filter": "<string, filter>",
  "Extractor": "<string, extractor>",
  "Script": "<string, script evaluating to true for NORMAL condition, e.g. rtt < 100 * 1000 * 1000>",
  "Level": "<string, fault level when Script becomes false: info, low, warn, high>",
  "PollInt": <int, interval in sec>,
  "Timeout": <int, timeout in sec>,
  "Retry": <int, retry count>,
  "Advice": "<string, detailed explanation in English on why this native polling configuration was selected, mentioning nanoseconds units and true=normal logic>"
}`

	if i18n.GetLang() == "ja" {
		system = `あなたはTWSNMP FKに特化したネットワーク監視専門家です。
ユーザーの入力した監視目的と対象ノードの情報に基づき、TWSNMP FKの組み込み仕様に完全に合致した正しいポーリング設定とパラメータ、アドバイスを生成してください。

### 【絶対順守】TWSNMP FK のスクリプト判定・変数仕様ルール:

1. **スクリプトの評価論理 (最重要)**:
   - TWSNMP FK の 'Script' は「**正常（正常稼働）である条件式 (true = 正常, false = 障害発動)**」を記述します！
   - ○ 正しい例 (Ping応答時間が100ms未満で正常): 'rtt < 100 * 1000 * 1000' （100ms未満なら true で正常、100ms以上だと false になり障害検知）
   - × 誤った例: 'rtt >= 100' （障害条件を書くと常時アラートになります）
   - ○ 正しい例 (HTTPステータスが200で正常): 'code == 200'
   - ○ 正しい例 (エラーログ件数が0で正常): 'count == 0'

2. **変数名と RTT の単位 (最重要)**:
   - 変数名に 'stats.' のような接頭辞を付けず、'rtt', 'code', 'status', 'count', 'exitCode' 等の直下変数を直接参照してください。
   - 'rtt' の単位は **ナノ秒 (ns)** です！（1 ms = 1,000,000 ns）。
   - 100ms は '100 * 1000 * 1000' または '100000000' (または 'rtt / 1000000 < 100') と記述します。

3. **ポーリング種別と設定例**:
   - 'ping': Mode: "" , "rtt", または "smoke" (Smokepingモード)。"smoke" モード時、Params で 'count=回数,size=サイズ' (例: 'count=10,size=64') を指定可能。判定スクリプトで利用可能な変数: 'rtt' / 'avg' (平均応答時間 ナノ秒), 'min', 'max', 'median', 'jitter' (ナノ秒単位), 'loss' (パケットロス率 %, 0.0〜100.0), 'fail', 'count', 'ttl'。Script例: 'loss < 10.0 && avg < 100 * 1000 * 1000' (ロス率10%未満かつ平均応答時間100ms未満で正常)。
   - 'snmp': Mode: "get", "stats" 等。Params: OID/MIB名。Script: 'hrProcessorLoad < 90.0' 等。
   - 'http': Mode: "" や "status", "https"。Script: 'code == 200' や 'rtt < 2000 * 1000 * 1000'。
   - 'tls': Mode: "expire"。Script: '30' (残り30日以上で正常)。
   - 'syslog' / 'trap': Filter: ログ正規表現。Script: 'count == 0' (0件で正常)。Params: "" (空文字)。
   - 'mqtt': Mode: "subscribe"。Params: ブローカーURL (例: "tcp://localhost:1883")。Filter: Topic。Script: ペイロードデータの判定式。
   - 'netflow': Mode: "traffic" や "count"。Filter: 送受信フィルタ条件 (例: "SrcAddr = 'x.x.x.x' and DstAddr = 'y.y.y.y'")。Params: "" (空文字)。
   - 'stun': Mode: "ipv4" (デフォルト) または "ipv6"。Params: STUNサーバー名 (例: "stun.cloudflare.com:3478"、空欄時はデフォルトサーバー)。判定スクリプトで利用可能な変数: 'ip' (取得したグローバルIP), 'oldip' (前回検知したIP), 'port' (外側ポート番号), 'host' (逆引きホスト名), 'local' (ローカルアドレス), 'rtt' (応答時間 ナノ秒)。Script例: 'oldip == "" || oldip == ip' (IPアドレス変化検知), 'rtt < 500 * 1000 * 1000' (応答遅延検知)。
   - 'env': 地球環境・防災・宇宙天気オープンAPI監視（APIキー不要）。Mode:
     * "quake" (地震情報 P2P地震情報/気象庁): Params: 'source=p2p,max_age=3600' (任意で 'lat=...,lon=...,pref=東京都')。変数: 'intensity' (対象地域震度 0〜7), 'max_intensity', 'magnitude', 'distance_km', 'depth_km'。Script例: 'intensity < 3.0'。
     * "liden" (気象庁LIDEN落雷監視): Params: 'radius=20,warn_radius=10' (任意で 'lat=...,lon=...')。変数: 'strike_count' (半径内落雷数), 'close_count' (警戒半径内落雷数), 'nearest_km' (最接近落雷距離km), 'cg_count', 'ic_count'。Script例: 'close_count == 0 && strike_count == 0'。
     * "space" (NOAA宇宙天気・太陽フレア・地磁気嵐): Params: ""。変数: 'flare_score' (A=0.x, B=1.x, C=2.x, M=3.x, X=4.x+), 'xray_flux' (W/m2), 'kp_index' (0〜9), 'g_scale' (0〜5)。Script例: 'flare_score < 3.0 && kp_index < 5.0'。
     * "weather" (Open-Meteo気象・気圧変化・大気不安定度): Params: "" (任意で 'lat=...,lon=...')。変数: 'temp' (気温℃), 'humidity' (湿度%), 'pressure' (現地気圧hPa), 'pressure_diff_3h' (3時間気圧変化hPa), 'cape' (J/kg), 'wind' (風速m/s), 'wind_gust' (最大瞬間風速m/s), 'precipitation', 'weather_code'。Script例: 'wind_gust < 15.0 && cape < 1000 && pressure_diff_3h > -5.0'。
   - 'command': 組み込みの ping, snmp, http, tls, syslog, mqtt, netflow, stun, env 等で実現不可能な場合のみ使用。

4. **ログフィルタ正規表現の汎化・抽象化ルール (最重要)**:
   - SyslogやSNMP Trapのログから 'Filter' (正規表現) を作成する際、単一ログのサンプルに含まれる「送信元ポート番号 (例: port 56332)」、「プロセスPID (例: [1234])」、「タイムスタンプ」、「セッションID」等の動的・可変な数値をそのまま固定値(リテラル)としてハードコードしないでください！
   - 送信元ポート番号やPID等は汎用パターン (例: 'port \\d+' や '\\d+') に置き換えるか、またはポート番号部分自体を省略して、次回以降に異なるポート番号等で発生する同一イベントログも確実に検知できるように汎用的な正規表現を生成してください。

5. **ログ監視 (syslog, trap, netflow, sflow等) の Params 設定ルール (最重要)**:
   - syslog, trap, netflow, sflow 等のログ監視ポーリングでは、対象ノードは紐付け先ノード (NodeID) で識別され、ログ絞り込みは Filter で行うため、Params (パラメータ) に送信元IPアドレスやホスト名を指定せず、空文字 "" に設定してください！

【重要ルール】
PingやHTTP等の計測で外部OSコマンド('command')を無理に使用せず、TWSNMP FKネイティブのポーリング種別('ping', 'http', 'snmp', 'tls', 'syslog', 'mqtt', 'netflow', 'stun')を優先選択してください。

必ず余計な説明を行わず、以下の構造のJSONオブジェクトのみを出力してください（Markdownのコードブロック枠線も不要）。

{
  "TemplateID": テンプレートID(該当するものがあれば数値、なければ0),
  "Name": "ポーリング名",
  "Type": "ポーリング種別(ping, snmp, http, tls, command, script, syslog, trap等)",
  "Mode": "モード",
  "Params": "パラメータ",
  "Filter": "フィルター条件式",
  "Extractor": "抽出式",
  "Script": "正常時にtrueとなるJavaScript判定式 (例: rtt < 100 * 1000 * 1000)",
  "Level": "Scriptがfalse(障害)となった時の障害レベル(info, low, warn, high)",
  "PollInt": ポーリング間隔(秒単位の数値),
  "Timeout": タイムアウト(秒単位の数値),
  "Retry": リトライ回数(数値),
  "Advice": "なぜこの設定が最適か、および単位(ナノ秒)と正常時trueの判定式に関するわかりやすい解説(日本語)"
}`
	}

	var userContentSB strings.Builder
	userContentSB.WriteString("# Target Node Information\n")
	if nodeInfoSB.Len() > 0 {
		userContentSB.WriteString(nodeInfoSB.String())
	} else {
		userContentSB.WriteString("No specific node selected.\n")
	}
	userContentSB.WriteString("\n# Available Polling Templates\n")
	userContentSB.WriteString(tmplSB.String())
	userContentSB.WriteString("\n# User Monitoring Purpose / Goal\n")
	if strings.TrimSpace(prompt) != "" {
		userContentSB.WriteString(prompt)
	} else {
		userContentSB.WriteString("Please suggest the top 1 most recommended polling setting for this node.")
	}

	history := []llms.MessageContent{
		llms.TextParts(llms.ChatMessageTypeSystem, system),
		llms.TextParts(llms.ChatMessageTypeHuman, userContentSB.String()),
	}

	resp, err := llm.GenerateContent(ctx, history)
	if err != nil {
		log.Printf("LLMAssistPolling err=%v", err)
		r.Error = err.Error()
		return r
	}
	if len(resp.Choices) < 1 {
		r.Error = "no response from LLM"
		return r
	}

	raw := strings.TrimSpace(resp.Choices[0].Content)
	if idx := strings.Index(raw, "{"); idx != -1 {
		if lastIdx := strings.LastIndex(raw, "}"); lastIdx != -1 && lastIdx > idx {
			raw = raw[idx : lastIdx+1]
		}
	}

	if err := json.Unmarshal([]byte(raw), r); err != nil {
		log.Printf("LLMAssistPolling json parse err=%v, raw=%s", err, resp.Choices[0].Content)
		r.Advice = resp.Choices[0].Content
	}
	return r
}

func (a *App) LLMGeneratePollingScript(pollingType, mode, purpose string) *LLMResp {
	system := `You are an expert in writing JavaScript evaluation scripts and regex extractors for TWSNMP FK.
CRITICAL RULES:
1. In TWSNMP FK, Script MUST evaluate to true when NORMAL / OK, and false when ALARM / FAULT.
2. 'rtt' unit is NANOSECONDS (ns) (1ms = 1,000,000ns). Example: rtt < 100 * 1000 * 1000 for RTT < 100ms.
3. DO NOT use 'stats.' prefix on variables; use direct variable names (rtt, code, count, status).`
	if i18n.GetLang() == "ja" {
		system = `あなたはTWSNMP FK用判定スクリプト記述の専門家です。
【重要ルール】:
1. Scriptは「正常である条件式 (true = 正常, false = 障害検知)」を記述してください。
2. rttの単位はナノ秒(ns)です (1ms = 1,000,000ns)。例: 100ms未満なら rtt < 100 * 1000 * 1000
3. 変数名に stats. 接頭辞を付けず、rtt, code, count, status 等を直接参照してください。`
	}
	prompt := fmt.Sprintf("Polling Type: %s, Mode: %s\nPurpose: %s", pollingType, mode, purpose)
	return a.llmAsk(prompt, system)
}

func (a *App) LLMExplainAddress() *LLMResp {
	nodes := make(map[string]string)
	datastore.ForEachNodes(func(n *datastore.NodeEnt) bool {
		nodes[n.ID] = n.Name
		return true
	})

	changeIP := make(map[string]int64)
	newIP := make(map[string]int64)
	changeMAC := make(map[string]bool)
	changeDetails := make(map[string]string)

	arpLogs := a.GetArpLogs()
	for i := len(arpLogs) - 1; i >= 0; i-- {
		if arpLogs[i].State == "Change" {
			changeIP[arpLogs[i].IP] = arpLogs[i].Time
			changeMAC[arpLogs[i].NewMAC] = true
			changeMAC[arpLogs[i].OldMAC] = true
			changeDetails[arpLogs[i].IP] = fmt.Sprintf("OldMAC: %s -> NewMAC: %s", arpLogs[i].OldMAC, arpLogs[i].NewMAC)
		} else {
			newIP[arpLogs[i].IP] = arpLogs[i].Time
		}
	}

	normalCount := 0
	abnormalCount := 0
	var abnormalSB strings.Builder

	datastore.ForEachArp(func(l *datastore.ArpEnt) bool {
		_, hasChangeIP := changeIP[l.IP]
		isAPIPA := strings.HasPrefix(l.IP, "169.254.")
		_, hasChangeMAC := changeMAC[l.MAC]

		if !hasChangeIP && !isAPIPA && !hasChangeMAC {
			normalCount++
			return true
		}

		abnormalCount++
		stateStr := "Normal"
		if isAPIPA {
			stateStr = "Duplicate / APIPA (169.254.x.x)"
		} else if hasChangeIP {
			stateStr = "IP Changed"
		} else if hasChangeMAC {
			stateStr = "MAC Changed"
		}

		nodeName := nodes[l.NodeID]
		firstStr := time.Unix(l.FirstTime, 0).Format(time.RFC3339)
		lastStr := time.Unix(l.LastTime, 0).Format(time.RFC3339)

		var lastChange string
		if t, ok := changeIP[l.IP]; ok && t > 0 {
			lastChange = time.Unix(0, t).Format(time.RFC3339)
		} else if t, ok := newIP[l.IP]; ok && t > 0 {
			lastChange = time.Unix(0, t).Format(time.RFC3339)
		}

		abnormalSB.WriteString(fmt.Sprintf("- IP: %s | MAC: %s | State: %s", l.IP, l.MAC, stateStr))
		if nodeName != "" {
			abnormalSB.WriteString(fmt.Sprintf(" | Node: %s", nodeName))
		}
		if l.Vendor != "" {
			abnormalSB.WriteString(fmt.Sprintf(" | Vendor: %s", l.Vendor))
		}
		if detail, ok := changeDetails[l.IP]; ok {
			abnormalSB.WriteString(fmt.Sprintf(" | Change Detail: %s", detail))
		}
		if lastChange != "" {
			abnormalSB.WriteString(fmt.Sprintf(" | Last Change Event: %s", lastChange))
		}
		abnormalSB.WriteString(fmt.Sprintf(" | First: %s | Last: %s\n", firstStr, lastStr))

		return true
	})

	var sb strings.Builder
	sb.WriteString("# Address Management Summary\n")
	sb.WriteString(fmt.Sprintf("- Normal Addresses Count: %d\n", normalCount))
	sb.WriteString(fmt.Sprintf("- Abnormal / Changed Addresses Count: %d\n", abnormalCount))

	if abnormalCount > 0 {
		sb.WriteString("\n# Abnormal / Changed Address Details\n")
		sb.WriteString(abnormalSB.String())
	} else {
		sb.WriteString("\nNo abnormal or changed addresses detected.\n")
	}

	system := `You are an expert in network operations and IP address management (IPAM / ARP monitoring).
Please analyze the provided address management summary and abnormal address details.

### Output Formatting Instructions:
1. Provide a brief overall summary of the address management status.
2. For the abnormal/changed address entries, DO NOT group them into representative examples or summarize them collectively.
3. Provide a detailed analysis for EACH individual abnormal address entry provided (or list all individual entries in a detailed markdown table).
4. Include the following for each entry:
   - Target Entry Info (IP address, MAC address, Node Name, Vendor)
   - State / Category (e.g., MAC Changed, IP Changed, Duplicate / APIPA)
   - Specific Issue Description
   - Security & Operational Risks
   - Estimated Root Cause
   - Recommended Troubleshooting / Action Items`

	if i18n.GetLang() == "ja" {
		system = `あなたはネットワーク運用およびIPアドレス管理（IPAM/ARP監視）の専門家です。
提示されたアドレス管理データ（正常アドレス件数、および正常以外のアドレスの詳細一覧）を分析し、解説を出力してください。

### 【必須出力フォーマット・記述ルール】
1. アドレス管理状況の全体概要を簡潔にまとめてください。
2. 正常以外（重複/169.254, IP変更, MAC変更）のアドレスについて、「代表エントリ（例）」として一部を省略・共通要約するのではなく、提示された各アドレスエントリ（対象IP・MAC・ノード名・ベンダー等）ごとに具体的な個別解説を行ってください。
3. 表形式（マークダウンテーブル）または個別詳細セクションにて、各エントリについて以下の項目を具体的に明記・解説してください：
   - 対象エントリ（IPアドレス、MACアドレス、ノード名、ベンダー情報）
   - 状態・種別（MAC変更、IP変更、重複/169.254等）
   - 主な問題点（該当機器における具体現象）
   - セキュリティ/運用リスク
   - 想定原因
   - 推奨される対策・確認手順`
	}

	return a.llmAsk(sb.String(), system)
}

func (a *App) LLMExplainCertMonitor() *LLMResp {
	now := time.Now().Unix()
	totalCount := 0
	normalCount := 0
	attentionCount := 0

	var certDetailsSB strings.Builder

	datastore.ForEachCertMonitors(func(c *datastore.CertMonitorEnt) bool {
		totalCount++
		isExpired := c.NotAfter > 0 && now > c.NotAfter
		remainingSec := c.NotAfter - now
		remainingDays := remainingSec / 86400
		isExpiringSoon := !isExpired && c.NotAfter > 0 && remainingDays <= 30
		hasError := c.State == "warn" || c.State == "error" || c.Error != ""

		expStatus := "Normal"
		if isExpired {
			expStatus = "Expired"
			attentionCount++
		} else if isExpiringSoon {
			expStatus = fmt.Sprintf("Expiring Soon (%d days remaining)", remainingDays)
			attentionCount++
		} else if hasError {
			expStatus = "Warning / Error"
			attentionCount++
		} else {
			normalCount++
		}

		tNotBefore := ""
		if c.NotBefore > 0 {
			tNotBefore = time.Unix(c.NotBefore, 0).Format(time.RFC3339)
		}
		tNotAfter := ""
		if c.NotAfter > 0 {
			tNotAfter = time.Unix(c.NotAfter, 0).Format(time.RFC3339)
		}

		certDetailsSB.WriteString(fmt.Sprintf("- Target: %s:%d | State: %s | Expiration Status: %s\n", c.Target, c.Port, c.State, expStatus))
		if c.Subject != "" {
			certDetailsSB.WriteString(fmt.Sprintf("  - Subject: %s\n", c.Subject))
		}
		if c.Issuer != "" {
			certDetailsSB.WriteString(fmt.Sprintf("  - Issuer: %s\n", c.Issuer))
		}
		if tNotBefore != "" {
			certDetailsSB.WriteString(fmt.Sprintf("  - Valid From: %s\n", tNotBefore))
		}
		if tNotAfter != "" {
			certDetailsSB.WriteString(fmt.Sprintf("  - Valid Until: %s (%d days remaining)\n", tNotAfter, remainingDays))
		}
		if c.SerialNumber != "" {
			certDetailsSB.WriteString(fmt.Sprintf("  - Serial Number: %s\n", c.SerialNumber))
		}
		certDetailsSB.WriteString(fmt.Sprintf("  - TLS Verification: %v\n", c.Verify))
		if c.Version != "" {
			certDetailsSB.WriteString(fmt.Sprintf("  - TLS Version: %s\n", c.Version))
		}
		if c.KeyExchange != "" {
			certDetailsSB.WriteString(fmt.Sprintf("  - Key Exchange: %s (PQC: %v)\n", c.KeyExchange, c.PQCKex))
		}
		if c.SignatureAlgorithm != "" {
			certDetailsSB.WriteString(fmt.Sprintf("  - Signature Algorithm: %s (PQC: %v)\n", c.SignatureAlgorithm, c.PQCCert))
		}
		if c.PQCStatus != "" {
			certDetailsSB.WriteString(fmt.Sprintf("  - PQC Status: %s\n", c.PQCStatus))
		}
		if c.Error != "" {
			certDetailsSB.WriteString(fmt.Sprintf("  - Error: %s\n", c.Error))
		}

		return true
	})

	var sb strings.Builder
	sb.WriteString("# Certificate Management Summary\n")
	sb.WriteString(fmt.Sprintf("- Total Certificates Monitored: %d\n", totalCount))
	sb.WriteString(fmt.Sprintf("- Normal Status Count: %d\n", normalCount))
	sb.WriteString(fmt.Sprintf("- Attention / Issue Count (Expired, Expiring Soon, Warning/Error): %d\n", attentionCount))

	if totalCount > 0 {
		sb.WriteString("\n# All Monitored Certificate Details\n")
		sb.WriteString(certDetailsSB.String())
	} else {
		sb.WriteString("\nNo server certificates are currently registered for monitoring.\n")
	}

	system := `You are an expert in TLS/SSL security and server certificate management.
Please analyze the provided certificate management data (all monitored server certificates including normal, expiring, expired, and errored entries).

### Output Formatting Instructions:
1. Provide a brief overall summary of the server certificate management status.
2. Present a clear breakdown or table for ALL monitored certificate entries (including normal ones), summarizing their domain/target, port, issuer, validity period, and remaining days.
3. Highlight any specific issues or risks (e.g., expired certificates, certificates expiring within 30 days, verification errors, hostname mismatches, connection errors).
4. For certificates with issues or upcoming expiration, provide step-by-step actionable recommendations:
   - Certificate renewal and re-issuance workflow (CSR generation, CA submission, certificate deployment)
   - Web/SSL server or proxy binding instructions (including intermediate certificate chain setup)
   - Recommendations for automated renewal solutions (e.g., Certbot / ACME protocol) if applicable
   - Guidance on addressing verification failures, self-signed certificates, or hostname mismatches.`

	if i18n.GetLang() == "ja" {
		system = `あなたはTLS/SSLセキュリティおよびサーバー証明書管理の専門家です。
提示されたサーバー証明書管理データ（正常な証明書を含む、登録されている全監視対象証明書の詳細情報、状態、有効期限、残日数、エラー内容等）を分析し、解説を出力してください。

### 【必須出力フォーマット・記述ルール】
1. サーバー証明書管理状況の全体概要を簡潔にまとめてください（総登録数、正常件数、期限切れ・期限切れ間近・エラー件数のサマリー）。
2. 正常な証明書も含め、すべての証明書エントリについてリストまたは表形式（マークダウンテーブル）で現状・状態（対象ホスト:ポート、Subject、Issuer、有効期限、残り日数、検証状態等）を整理・解説してください。
3. 期限切れ、期限切れ間近（30日以内等）、検証エラー（ホスト名不一致、自己署名、ルートCA非信頼等）、接続失敗などの問題点・リスクがあるエントリを明記し、セキュリティおよび運用上のリスク評価を行ってください。
4. 問題点がある証明書や期限切れ間近の証明書について、具体的に推奨される対処方法・運用手順を分かりやすく解説してください：
   - 証明書の更新・再発行手順（CSR作成、CA申請、証明書インポート）
   - Web/SSLサーバーやリバースプロキシへの証明書・中間証明書のバインド／適用手順
   - Let's Encrypt等の自動更新（certbot, ACME protocol）の活用および設定確認
   - ホスト名ミスマッチや自己署名証明書の場合の運用上の留意点・対処法`
	}

	return a.llmAsk(sb.String(), system)
}

func cleanPollingName(event string) string {
	if event == "" {
		return ""
	}
	name := event
	if idx := strings.Index(name, "["); idx >= 0 {
		name = strings.TrimSpace(name[:idx])
	}
	if idx := strings.Index(name, ":"); idx >= 0 {
		name = strings.TrimSpace(name[idx+1:])
	}
	if idx := strings.LastIndex(name, "("); idx > 0 && strings.HasSuffix(name, ")") {
		name = strings.TrimSpace(name[:idx])
	}
	if name == "" {
		return event
	}
	return name
}

// --- Report AI Explanations ---

func (a *App) LLMExplainNodeReport(nodeID, tab string) *LLMResp {
	n := datastore.GetNode(nodeID)
	if n == nil {
		return &LLMResp{Error: "node not found"}
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# Node Report: %s (IP: %s, State: %s)\n", n.Name, n.IP, n.State))
	sb.WriteString(fmt.Sprintf("Active Tab: %s\n\n", tab))

	switch tab {
	case "hostinfo":
		hr := a.GetHostResource(nodeID)
		if hr == nil || len(hr.System) == 0 {
			return &LLMResp{Error: "host resource data not found"}
		}
		sb.WriteString("## Host Info & System Resource Data\n")
		for _, sys := range hr.System {
			sb.WriteString(fmt.Sprintf("- %s: %s\n", sys.Key, sys.Value))
		}
	case "storage":
		hr := a.GetHostResource(nodeID)
		if hr == nil || len(hr.Storage) == 0 {
			return &LLMResp{Error: "storage data not found"}
		}
		sb.WriteString("## Storage Devices Data\n")
		for _, s := range hr.Storage {
			usage := 0.0
			if s.Size > 0 {
				usage = float64(s.Used) / float64(s.Size) * 100
			}
			sb.WriteString(fmt.Sprintf("- Storage: %s | Type: %s | Size: %d | Used: %d (%.2f%%)\n", s.Descr, s.Type, s.Size, s.Used, usage))
		}
	case "filesystem":
		hr := a.GetHostResource(nodeID)
		if hr == nil || len(hr.FileSystem) == 0 {
			return &LLMResp{Error: "filesystem data not found"}
		}
		sb.WriteString("## Filesystem Data\n")
		for _, fs := range hr.FileSystem {
			sb.WriteString(fmt.Sprintf("- Mount: %s | Type: %s | Remote: %s | Access: %d\n", fs.Mount, fs.Type, fs.Remote, fs.Access))
		}
	case "process":
		hr := a.GetHostResource(nodeID)
		if hr == nil || len(hr.Process) == 0 {
			return &LLMResp{Error: "process data not found"}
		}
		sb.WriteString("## Top Process List (by CPU/Mem)\n")
		for i, p := range hr.Process {
			if i >= 30 {
				break
			}
			sb.WriteString(fmt.Sprintf("- PID: %v | Name: %s | Path: %s | CPU: %v | Mem: %v KB\n", p.PID, p.Name, p.Path, p.CPU, p.Mem))
		}
	case "panel":
		ports := a.GetVPanelPorts(nodeID)
		sb.WriteString("## VPanel Port States Data\n")
		for _, p := range ports {
			sb.WriteString(fmt.Sprintf("- Port: %d (%s) | State: %s | Speed: %d | InBytes: %d | OutBytes: %d | InError: %d | OutError: %d\n", p.Index, p.Name, p.State, p.Speed, p.InBytes, p.OutBytes, p.InError, p.OutError))
		}
	case "log":
		sb.WriteString("## Node Event Logs Data\n")
		logs := a.GetEventLogs(EventLogFilterEnt{NodeID: nodeID})
		for i, l := range logs {
			if i >= 30 {
				break
			}
			sb.WriteString(fmt.Sprintf("- Time: %s | Level: %s | Type: %s | Event: %s\n", time.Unix(0, l.Time).Format(time.RFC3339), l.Level, l.Type, l.Event))
		}
	case "downtime":
		sb.WriteString("## Node Downtime & SLA Analysis (Polling Events)\n")
		logs := a.GetEventLogs(EventLogFilterEnt{NodeID: nodeID})
		pollings := a.GetPollings(nodeID)
		var pollingLogs []*datastore.EventLogEnt
		for _, l := range logs {
			if l.Type == "polling" && l.Level != "unknown" {
				pollingLogs = append(pollingLogs, l)
			}
		}

		if len(pollingLogs) > 0 {
			minT := pollingLogs[0].Time
			maxT := pollingLogs[len(pollingLogs)-1].Time
			for _, l := range pollingLogs {
				if l.Time < minT {
					minT = l.Time
				}
				if l.Time > maxT {
					maxT = l.Time
				}
			}
			totalSpanSec := float64(maxT-minT) / 1e9
			if totalSpanSec <= 0 {
				totalSpanSec = 1
			}

			type pollingGroup struct {
				event string
				logs  []*datastore.EventLogEnt
			}
			pollingMap := make(map[string]*pollingGroup)
			for _, l := range pollingLogs {
				pName := cleanPollingName(l.Event)
				if pName == "" {
					pName = "default"
				}
				g, ok := pollingMap[pName]
				if !ok {
					g = &pollingGroup{event: pName}
					pollingMap[pName] = g
				}
				g.logs = append(g.logs, l)
			}

			type interval struct {
				start   int64
				end     int64
				ongoing bool
			}
			type pollingResult struct {
				event    string
				sla      float64
				downtime float64
				maxSec   float64
				count    int
				ongoing  bool
			}

			mergeIntervals := func(list []interval) (float64, float64) {
				if len(list) == 0 {
					return 0, 0
				}
				sort.Slice(list, func(i, j int) bool {
					return list[i].start < list[j].start
				})
				var merged []interval
				curr := list[0]
				for i := 1; i < len(list); i++ {
					nxt := list[i]
					if nxt.start <= curr.end {
						if nxt.end > curr.end {
							curr.end = nxt.end
						}
						if nxt.ongoing {
							curr.ongoing = true
						}
					} else {
						merged = append(merged, curr)
						curr = nxt
					}
				}
				merged = append(merged, curr)

				tot := float64(0)
				maxDur := float64(0)
				for _, m := range merged {
					dur := float64(m.end-m.start) / 1e9
					if dur > 0 {
						tot += dur
						if dur > maxDur {
							maxDur = dur
						}
					}
				}
				return tot, maxDur
			}

			var pollingResults []pollingResult
			var nodeAllIntervals []interval
			var totalRecoveredSec float64
			var recoveredCount int
			var allIncidentsCount int
			var ongoingPollingCount int

			for _, g := range pollingMap {
				isDown := false
				downStart := int64(0)
				var intervals []interval
				var incidentsCount int

				for _, l := range g.logs {
					switch l.Level {
					case "high", "low", "warn":
						if !isDown {
							isDown = true
							downStart = l.Time
						}
					case "repair", "normal":
						if isDown {
							durSec := float64(l.Time-downStart) / 1e9
							if durSec < 0 {
								durSec = 0
							}
							intervals = append(intervals, interval{start: downStart, end: l.Time, ongoing: false})
							totalRecoveredSec += durSec
							recoveredCount++
							incidentsCount++
							allIncidentsCount++
							isDown = false
						} else if l.Level == "repair" {
							durSec := float64(l.Time-minT) / 1e9
							if durSec > 0 {
								intervals = append(intervals, interval{start: minT, end: l.Time, ongoing: false})
								totalRecoveredSec += durSec
								recoveredCount++
								incidentsCount++
								allIncidentsCount++
							}
						}
					}
				}

				if isDown {
					durSec := float64(maxT-downStart) / 1e9
					if durSec < 0 {
						durSec = 0
					}
					intervals = append(intervals, interval{start: downStart, end: maxT, ongoing: true})
					incidentsCount++
					allIncidentsCount++
				}

				mergedTotal, mergedMax := mergeIntervals(intervals)
				hasOngoing := false
				for _, inv := range intervals {
					if inv.ongoing {
						hasOngoing = true
						break
					}
				}
				if hasOngoing {
					ongoingPollingCount++
				}

				pSLA := (1.0 - mergedTotal/totalSpanSec) * 100.0
				if pSLA < 0 {
					pSLA = 0
				}
				if pSLA > 100 {
					pSLA = 100
				}

				pollingResults = append(pollingResults, pollingResult{
					event:    g.event,
					sla:      pSLA,
					downtime: mergedTotal,
					maxSec:   mergedMax,
					count:    incidentsCount,
					ongoing:  hasOngoing,
				})

				nodeAllIntervals = append(nodeAllIntervals, intervals...)
			}

			nodeTotalDowntime, nodeMaxDowntime := mergeIntervals(nodeAllIntervals)
			nodeSLA := (1.0 - nodeTotalDowntime/totalSpanSec) * 100.0
			if nodeSLA < 0 {
				nodeSLA = 0
			}
			if nodeSLA > 100 {
				nodeSLA = 100
			}
			mttrSec := float64(0)
			if recoveredCount > 0 {
				mttrSec = totalRecoveredSec / float64(recoveredCount)
			}

			sb.WriteString(fmt.Sprintf("Node Overall SLA (Availability): %.3f%%\n", nodeSLA))
			sb.WriteString(fmt.Sprintf("Node Total Downtime: %.1f sec (%.2f min)\n", nodeTotalDowntime, nodeTotalDowntime/60.0))
			sb.WriteString(fmt.Sprintf("Node Max Downtime: %.1f sec (%.2f min)\n", nodeMaxDowntime, nodeMaxDowntime/60.0))
			sb.WriteString(fmt.Sprintf("Total Incidents: %d (Ongoing Polling Items: %d)\n", allIncidentsCount, ongoingPollingCount))
			sb.WriteString(fmt.Sprintf("MTTR (Mean Time To Recovery): %.1f sec (%.2f min)\n\n", mttrSec, mttrSec/60.0))

			for _, p := range pollings {
				if _, ok := pollingMap[p.Name]; !ok {
					isFail := p.State == "high" || p.State == "low" || p.State == "warn"
					sla := float64(100)
					incidents := 0
					if isFail {
						sla = 0
						incidents = 1
						allIncidentsCount++
						ongoingPollingCount++
					}
					pollingResults = append(pollingResults, pollingResult{
						event:    p.Name,
						sla:      sla,
						downtime: 0,
						maxSec:   0,
						count:    incidents,
						ongoing:  isFail,
					})
				}
			}

			sb.WriteString("Polling Item SLA & Downtime Breakdown:\n")
			for _, r := range pollingResults {
				sb.WriteString(fmt.Sprintf("  - Polling '%s': SLA = %.3f%%, Total Downtime = %.1f min, Max Downtime = %.1f min, Incidents = %d (Ongoing: %v)\n",
					r.event, r.sla, r.downtime/60.0, r.maxSec/60.0, r.count, r.ongoing))
			}
		} else if len(pollings) > 0 {
			allIncidents := 0
			ongoingCount := 0
			for _, p := range pollings {
				if p.State == "high" || p.State == "low" || p.State == "warn" {
					allIncidents++
					ongoingCount++
				}
			}
			nodeSLA := float64(100)
			if ongoingCount > 0 {
				nodeSLA = 0
			}
			sb.WriteString(fmt.Sprintf("Node Overall SLA (Availability): %.3f%%\n", nodeSLA))
			sb.WriteString(fmt.Sprintf("Total Incidents: %d (Ongoing Polling Items: %d)\n", allIncidents, ongoingCount))
			sb.WriteString("Polling Item SLA & Downtime Breakdown:\n")
			for _, p := range pollings {
				sla := float64(100)
				isFail := p.State == "high" || p.State == "low" || p.State == "warn"
				inc := 0
				if isFail {
					sla = 0
					inc = 1
				}
				sb.WriteString(fmt.Sprintf("  - Polling '%s': State = %s, SLA = %.3f%%, Total Downtime = 0.0 min, Incidents = %d (Ongoing: %v)\n",
					p.Name, p.State, sla, inc, isFail))
			}
		} else {
			sb.WriteString("No polling logs or pollings found for downtime analysis.\n")
		}
	default:
		return &LLMResp{Error: "invalid tab for AI explanation"}
	}

	system := "You are a network operations expert. Analyze the provided node report data and explain current status, risks, and recommended actions."
	if i18n.GetLang() == "ja" {
		system = "あなたはネットワークインフラ運用の専門家です。提示されたノードレポートデータを分析し、現在の状態、過負荷・障害リスク、推奨される確認・対策手順について分かりやすく解説してください。"
	}
	if tab == "downtime" {
		system = "You are a network reliability engineer. Analyze the provided node downtime & SLA data, explain availability performance, bottleneck polling items, and recommend operational improvements."
		if i18n.GetLang() == "ja" {
			system = "あなたはネットワーク障害監視とSLAの専門家です。提示されたノードの障害ログ、ポーリング別ダウンタイムおよびSLA（稼働率）集計結果を分析し、ノードの稼働状態、障害発生傾向、ボトルネックとなっている監視項目、および改善策について、必ず日本語で分かりやすく解説・回答してください。"
		}
	}
	return a.llmAsk(sb.String(), system)
}

func (a *App) LLMExplainAddressReport(ipam []*IPAMRangeEnt, tab string) *LLMResp {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# IP Address / IPAM Report (Tab: %s)\n\n", tab))

	if tab == "ipam" {
		if len(ipam) == 0 {
			ipam = a.GetIPAM()
		}
		b, _ := json.MarshalIndent(ipam, "", "  ")
		sb.WriteString("## IPAM Summary & Ranges Data\n")
		sb.WriteString(string(b))
	} else {
		sb.WriteString("## IP to MAC Relationship Data\n")
		count := 0
		datastore.ForEachArp(func(l *datastore.ArpEnt) bool {
			count++
			if count <= 50 {
				sb.WriteString(fmt.Sprintf("- IP: %s | MAC: %s | Vendor: %s\n", l.IP, l.MAC, l.Vendor))
			}
			return true
		})
	}

	system := "You are an IPAM and network architecture expert. Analyze the provided IP address report data and explain IP usage efficiency, subnet allocation, duplicate IP risks, and recommendations."
	if i18n.GetLang() == "ja" {
		system = "あなたはIPAMおよびネットワークの専門家です。提示されたIPアドレスレポートデータを分析し、IPアドレスの使用効率、枯渇リスク、サブネットの構成、および注意すべきIP/MACエントリについて分かりやすく解説してください。"
	}
	return a.llmAsk(sb.String(), system)
}

func (a *App) LLMExplainArpReport(logs []*datastore.ArpLogEnt, tab string) *LLMResp {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# ARP Log Report (Tab: %s)\n\n", tab))

	sb.WriteString(fmt.Sprintf("Total ARP Log Entries in Report: %d\n", len(logs)))
	for i, l := range logs {
		if i >= 40 {
			break
		}
		tStr := time.Unix(0, l.Time).Format(time.RFC3339)
		sb.WriteString(fmt.Sprintf("- Time: %s | IP: %s | State: %s | NewMAC: %s | OldMAC: %s\n", tStr, l.IP, l.State, l.NewMAC, l.OldMAC))
	}

	system := "You are a network security analyst. Analyze the provided ARP log entries and explain ARP activity, MAC changes, potential spoofing risks, and recommended verification."
	if i18n.GetLang() == "ja" {
		system = "あなたはネットワークセキュリティのアナリストです。提示されたARPログデータを分析し、MACアドレスの変更、新規IPの検出傾向、ARPスプーフィング等の潜在的リスク、および確認事項について、必ず日本語で分かりやすく解説・回答してください。"
	}
	return a.llmAsk(sb.String(), system)
}

func (a *App) LLMExplainEventLogReport(logs []*datastore.EventLogEnt, tab string) *LLMResp {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# Event Log Report (Tab: %s)\n\n", tab))

	sb.WriteString(fmt.Sprintf("Total Event Log Entries in Report: %d\n", len(logs)))
	stateMap := make(map[string]int)
	nodeMap := make(map[string]int)

	for i, l := range logs {
		stateMap[l.Level]++
		if l.NodeName != "" {
			nodeMap[l.NodeName]++
		}
		if i < 30 {
			tStr := time.Unix(0, l.Time).Format(time.RFC3339)
			sb.WriteString(fmt.Sprintf("- Time: %s | Level: %s | Node: %s | Event: %s\n", tStr, l.Level, l.NodeName, l.Event))
		}
	}

	sb.WriteString("\n## Summary Statistics\n")
	sb.WriteString("Level Breakdown:\n")
	for lvl, cnt := range stateMap {
		pct := float64(cnt) / float64(len(logs)) * 100
		sb.WriteString(fmt.Sprintf("  - %s: %d (%.1f%%)\n", lvl, cnt, pct))
	}
	sb.WriteString("Top Node Event Count:\n")
	for node, cnt := range nodeMap {
		sb.WriteString(fmt.Sprintf("  - %s: %d\n", node, cnt))
	}

	if tab == "downtime" {
		sb.WriteString("\n## Downtime & SLA Analysis (Polling Events, Repair-Only Recovery, Interval Merged)\n")
		var pollingLogs []*datastore.EventLogEnt
		for _, l := range logs {
			if l.Type == "polling" && l.Level != "unknown" {
				pollingLogs = append(pollingLogs, l)
			}
		}

		if len(pollingLogs) > 0 {
			minT := pollingLogs[0].Time
			maxT := pollingLogs[len(pollingLogs)-1].Time
			for _, l := range pollingLogs {
				if l.Time < minT {
					minT = l.Time
				}
				if l.Time > maxT {
					maxT = l.Time
				}
			}
			totalSpanSec := float64(maxT-minT) / 1e9
			if totalSpanSec <= 0 {
				totalSpanSec = 1
			}

			// ポーリング単位でグループ化
			type pollingGroup struct {
				nodeID   string
				nodeName string
				event    string
				logs     []*datastore.EventLogEnt
			}
			pollingMap := make(map[string]*pollingGroup)
			for _, l := range pollingLogs {
				pName := cleanPollingName(l.Event)
				pKey := fmt.Sprintf("%s_%s_%s", l.NodeID, l.NodeName, pName)
				g, ok := pollingMap[pKey]
				if !ok {
					nName := l.NodeName
					if nName == "" {
						nName = l.NodeID
					}
					if nName == "" {
						nName = "unknown"
					}
					g = &pollingGroup{
						nodeID:   l.NodeID,
						nodeName: nName,
						event:    pName,
					}
					pollingMap[pKey] = g
				}
				g.logs = append(g.logs, l)
			}

			type interval struct {
				start   int64
				end     int64
				ongoing bool
			}
			nodeIntervals := make(map[string][]interval)
			var totalRecoveredSec float64
			var recoveredCount int
			var allIncidentsCount int

			for _, g := range pollingMap {
				isDown := false
				downStart := int64(0)
				nKey := g.nodeName

				for _, l := range g.logs {
					switch l.Level {
					case "high", "low", "warn":
						if !isDown {
							isDown = true
							downStart = l.Time
						}
					case "repair", "normal":
						if isDown {
							dur := float64(l.Time-downStart) / 1e9
							nodeIntervals[nKey] = append(nodeIntervals[nKey], interval{start: downStart, end: l.Time, ongoing: false})
							totalRecoveredSec += dur
							recoveredCount++
							allIncidentsCount++
							isDown = false
						} else if l.Level == "repair" {
							// 復旧のみ -> minT 開始
							dur := float64(l.Time-minT) / 1e9
							if dur > 0 {
								nodeIntervals[nKey] = append(nodeIntervals[nKey], interval{start: minT, end: l.Time, ongoing: false})
								totalRecoveredSec += dur
								recoveredCount++
								allIncidentsCount++
							}
						}
					}
				}
				if isDown {
					nodeIntervals[nKey] = append(nodeIntervals[nKey], interval{start: downStart, end: maxT, ongoing: true})
					allIncidentsCount++
				}
			}

			// ノード単位で区間マージ
			type nodeRes struct {
				name     string
				downtime float64
				maxSec   float64
				count    int
				sla      float64
				ongoing  bool
			}
			var results []nodeRes
			var globalTotalDowntime float64
			var globalMaxDowntime float64
			var ongoingNodeCount int

			for nName, list := range nodeIntervals {
				if len(list) == 0 {
					continue
				}
				sort.Slice(list, func(i, j int) bool {
					return list[i].start < list[j].start
				})
				var merged []interval
				curr := list[0]
				for i := 1; i < len(list); i++ {
					nxt := list[i]
					if nxt.start <= curr.end {
						if nxt.end > curr.end {
							curr.end = nxt.end
						}
						if nxt.ongoing {
							curr.ongoing = true
						}
					} else {
						merged = append(merged, curr)
						curr = nxt
					}
				}
				merged = append(merged, curr)

				nTotal := float64(0)
				nMax := float64(0)
				hasOngoing := false
				for _, m := range merged {
					dur := float64(m.end-m.start) / 1e9
					if dur > 0 {
						nTotal += dur
						if dur > nMax {
							nMax = dur
						}
					}
					if m.ongoing {
						hasOngoing = true
					}
				}

				if hasOngoing {
					ongoingNodeCount++
				}
				if nMax > globalMaxDowntime {
					globalMaxDowntime = nMax
				}
				globalTotalDowntime += nTotal

				nSLA := (1.0 - nTotal/totalSpanSec) * 100.0
				if nSLA < 0 {
					nSLA = 0
				}
				results = append(results, nodeRes{
					name:     nName,
					downtime: nTotal,
					maxSec:   nMax,
					count:    len(list),
					sla:      nSLA,
					ongoing:  hasOngoing,
				})
			}

			mttrSec := float64(0)
			if recoveredCount > 0 {
				mttrSec = totalRecoveredSec / float64(recoveredCount)
			}
			nodeCount := len(results)
			if nodeCount == 0 {
				nodeCount = 1
			}
			sumSLA := float64(0)
			for _, r := range results {
				sumSLA += r.sla
			}
			overallSLA := sumSLA / float64(nodeCount)

			sb.WriteString(fmt.Sprintf("Monitored Nodes Count: %d\n", nodeCount))
			sb.WriteString(fmt.Sprintf("Total Incidents (Polling Level): %d (Ongoing Nodes: %d)\n", allIncidentsCount, ongoingNodeCount))
			sb.WriteString(fmt.Sprintf("Overall SLA (Availability): %.3f%%\n", overallSLA))
			sb.WriteString(fmt.Sprintf("MTTR: %.1f sec (%.2f min)\n", mttrSec, mttrSec/60.0))
			sb.WriteString(fmt.Sprintf("Max Downtime: %.1f sec (%.2f min)\n", globalMaxDowntime, globalMaxDowntime/60.0))
			sb.WriteString(fmt.Sprintf("Total Downtime Sum: %.1f sec (%.2f min)\n", globalTotalDowntime, globalTotalDowntime/60.0))
			sb.WriteString("Node SLA & Downtime Breakdown:\n")
			for _, r := range results {
				sb.WriteString(fmt.Sprintf("  - Node '%s': SLA = %.3f%%, Total Downtime = %.1f min, Max Downtime = %.1f min, Incidents = %d (Ongoing: %v)\n",
					r.name, r.sla, r.downtime/60.0, r.maxSec/60.0, r.count, r.ongoing))
			}
		}
	}

	system := "You are a log analysis and monitoring expert. Analyze the provided event log report data and explain system health, SLA performance, downtime bottlenecks, frequent issue nodes, error level trends, and recommendations."
	if i18n.GetLang() == "ja" {
		system = "あなたはログ解析と障害監視の専門家です。提示されたイベントログデータおよびダウンタイム・SLA集計結果を分析し、システム全体の障害傾向、SLA達成率、稼働率のボトルネック、頻発ノード、重要度別の発生状況、および改善策について、必ず日本語で分かりやすく解説・回答してください。"
	}
	return a.llmAsk(sb.String(), system)
}

func (a *App) LLMExplainSyslogReport(logs []*datastore.SyslogEnt, tab string) *LLMResp {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# Syslog Report (Tab: %s)\n\n", tab))

	sb.WriteString(fmt.Sprintf("Total Syslog Entries in Report: %d\n", len(logs)))
	hostMap := make(map[string]int)
	levelMap := make(map[string]int)
	severityMap := make(map[int]int)

	for i, l := range logs {
		if l.Host != "" {
			hostMap[l.Host]++
		}
		if l.Level != "" {
			levelMap[l.Level]++
		}
		severityMap[l.Severity]++

		if i < 30 {
			tStr := time.Unix(0, l.Time).Format(time.RFC3339)
			sb.WriteString(fmt.Sprintf("- Time: %s | Host: %s | Level: %s | Severity: %d | Tag: %s | Msg: %s\n", tStr, l.Host, l.Level, l.Severity, l.Tag, l.Message))
		}
	}

	sb.WriteString("\n## Summary Statistics\n")
	if len(levelMap) > 0 {
		sb.WriteString("Level (State) Breakdown:\n")
		for lvl, cnt := range levelMap {
			pct := float64(cnt) / float64(len(logs)) * 100
			sb.WriteString(fmt.Sprintf("  - %s: %d (%.1f%%)\n", lvl, cnt, pct))
		}
	}
	if len(severityMap) > 0 {
		sb.WriteString("Severity Breakdown:\n")
		for sev, cnt := range severityMap {
			pct := float64(cnt) / float64(len(logs)) * 100
			sb.WriteString(fmt.Sprintf("  - Severity %d: %d (%.1f%%)\n", sev, cnt, pct))
		}
	}
	if len(hostMap) > 0 {
		sb.WriteString("Top Syslog Sender Hosts:\n")
		for h, cnt := range hostMap {
			sb.WriteString(fmt.Sprintf("  - %s: %d\n", h, cnt))
		}
	}

	switch tab {
	case "anomaly":
		sb.WriteString("\nNote: The user is analyzing the Anomaly Detection tab. Focus on identifying rare/unusual log patterns, suspicious security keywords, unusual hosts/tags, and high anomaly score causes.\n")
	case "sigma":
		sb.WriteString("\nNote: The user is analyzing the Sigma Threat & Compliance Detection tab. Focus on explaining matched Sigma rules, threat severity (Critical/High), potential attack techniques (MITRE ATT&CK), compliance violations, and recommended remediation steps.\n")
	}

	system := "You are a Syslog, cyber threat detection, and server operations expert. Analyze the Syslog report data and explain message severity trends, top logging hosts, threat/anomaly detection results, and recommended actions."
	if i18n.GetLang() == "ja" {
		system = "あなたはSyslog、サイバー脅威検知、およびサーバー運用の専門家です。提示されたSyslogデータを分析し、重大度別の発生傾向、主要送信ホスト、Sigmaルールによる脅威検知結果やコンプライアンス監査違反、および運用上の推奨対策について、必ず日本語で分かりやすく解説・回答してください。"
	}
	return a.llmAsk(sb.String(), system)
}

func (a *App) LLMExplainTrapReport(traps []*datastore.TrapEnt, tab string) *LLMResp {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# SNMP Trap Report (Tab: %s)\n\n", tab))

	sb.WriteString(fmt.Sprintf("Total SNMP Trap Entries in Report: %d\n", len(traps)))
	fromMap := make(map[string]int)
	typeMap := make(map[string]int)

	for i, tr := range traps {
		if tr.FromAddress != "" {
			fromMap[tr.FromAddress]++
		}
		if tr.TrapType != "" {
			typeMap[tr.TrapType]++
		}
		if i < 30 {
			tStr := time.Unix(0, tr.Time).Format(time.RFC3339)
			sb.WriteString(fmt.Sprintf("- Time: %s | From: %s | TrapType: %s | Vars: %s\n", tStr, tr.FromAddress, tr.TrapType, tr.Variables))
		}
	}

	sb.WriteString("\n## Summary Statistics\n")
	sb.WriteString("Trap Type Breakdown:\n")
	for tp, cnt := range typeMap {
		sb.WriteString(fmt.Sprintf("  - %s: %d\n", tp, cnt))
	}
	sb.WriteString("Top Sender IP Addresses:\n")
	for ip, cnt := range fromMap {
		sb.WriteString(fmt.Sprintf("  - %s: %d\n", ip, cnt))
	}

	system := "You are an SNMP Trap monitoring expert. Analyze the SNMP Trap report data and explain alert frequency, affected network equipment, trap types, and remediation steps."
	if i18n.GetLang() == "ja" {
		system = "あなたはSNMP Trap監視の専門家です。提示されたSNMP Trapデータを分析し、Trap発生頻度、影響を受けている機器、警告種別、および具体的な対処手順について、必ず日本語で分かりやすく解説・回答してください。"
	}
	return a.llmAsk(sb.String(), system)
}

func (a *App) LLMExplainNetFlowReport(flows []*datastore.NetFlowEnt, tab string) *LLMResp {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# NetFlow / IPFIX Report (Tab: %s)\n\n", tab))

	sb.WriteString(fmt.Sprintf("Total Flow Records in Report: %d\n", len(flows)))
	for i, f := range flows {
		if i >= 30 {
			break
		}
		tStr := time.Unix(0, f.Time).Format(time.RFC3339)
		sb.WriteString(fmt.Sprintf("- Time: %s | Src: %s:%d -> Dst: %s:%d | Proto: %v | Bytes: %d | Packets: %d\n", tStr, f.SrcAddr, f.SrcPort, f.DstAddr, f.DstPort, f.Protocol, f.Bytes, f.Packets))
	}

	system := "You are a network traffic flow analyst. Analyze the NetFlow data and explain traffic volume trends, top communication pairs, bandwidth usage, and anomaly detection."
	if i18n.GetLang() == "ja" {
		system = "あなたはネットワークトラフィックフローのアナリストです。提示されたNetFlowデータを分析し、トラフィック量、主要通信ペア、帯域占有傾向、および異常な通信パターンについて、必ず日本語で分かりやすく解説・回答してください。"
	}
	return a.llmAsk(sb.String(), system)
}

func (a *App) LLMExplainSFlowReport(flows []*datastore.SFlowEnt, tab string) *LLMResp {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# sFlow Report (Tab: %s)\n\n", tab))

	sb.WriteString(fmt.Sprintf("Total sFlow Records in Report: %d\n", len(flows)))
	for i, f := range flows {
		if i >= 30 {
			break
		}
		tStr := time.Unix(0, f.Time).Format(time.RFC3339)
		sb.WriteString(fmt.Sprintf("- Time: %s | Src: %s:%d -> Dst: %s:%d | Proto: %s | Bytes: %d\n", tStr, f.SrcAddr, f.SrcPort, f.DstAddr, f.DstPort, f.Protocol, f.Bytes))
	}

	system := "You are an sFlow traffic analysis expert. Analyze the sFlow data and explain traffic flows, heavy talkers, bandwidth consumption, and potential security anomalies."
	if i18n.GetLang() == "ja" {
		system = "あなたはsFlowトラフィック分析の専門家です。提示されたsFlowデータを分析し、主要な通信フロー、高トラフィック送信元、帯域影響、および異常通信の有無について、必ず日本語で分かりやすく解説・回答してください。"
	}
	return a.llmAsk(sb.String(), system)
}

func (a *App) LLMExplainSFlowCounterReport(counters []*datastore.SFlowCounterEnt, tab string) *LLMResp {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# sFlow Counter Report (Tab: %s)\n\n", tab))

	sb.WriteString(fmt.Sprintf("Total sFlow Counter Entries in Report: %d\n", len(counters)))
	for i, c := range counters {
		if i >= 30 {
			break
		}
		tStr := time.Unix(0, c.Time).Format(time.RFC3339)
		sb.WriteString(fmt.Sprintf("- Time: %s | Remote: %s | Type: %s | Data: %s\n", tStr, c.Remote, c.Type, c.Data))
	}

	system := "You are a switch port statistics expert. Analyze the sFlow counter data and explain port traffic loads, interface error rates, dropped packets, and switch bottleneck points."
	if i18n.GetLang() == "ja" {
		system = "あなたはスイッチポート統計の専門家です。提示されたsFlowカウンターデータを分析し、ポート別トラフィック負荷、エラー/ドロップパケットの発生状況、およびスイッチのボトルネック箇所について、必ず日本語で分かりやすく解説・回答してください。"
	}
	return a.llmAsk(sb.String(), system)
}

func (a *App) LLMExplainMqttReport(stats []*datastore.MqttStatEnt, tab string) *LLMResp {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# MQTT Report (Tab: %s)\n\n", tab))

	sb.WriteString(fmt.Sprintf("Total MQTT Stat Entries in Report: %d\n", len(stats)))
	for i, s := range stats {
		if i >= 30 {
			break
		}
		sb.WriteString(fmt.Sprintf("- ClientID: %s | Remote: %s | Topic: %s | Count: %d | State: %s\n", s.ClientID, s.Remote, s.Topic, s.Count, s.State))
	}

	system := "You are an MQTT broker and IoT operations expert. Analyze the MQTT statistics data and explain client message volumes, topic hierarchy distribution, connection issues, and anomalies."
	if i18n.GetLang() == "ja" {
		system = "あなたはMQTTブローカーおよびIoT運用の専門家です。提示されたMQTT統計データを分析し、クライアント毎のメッセージ量、トピック階層の集中度、接続状態・切断エラー、および不審なクライアント動作について、必ず日本語で分かりやすく解説・回答してください。"
	}
	return a.llmAsk(sb.String(), system)
}

func (a *App) LLMExplainPollingReport(nodeID string) *LLMResp {
	var sb strings.Builder
	p := datastore.GetPolling(nodeID)
	if p == nil {
		return &LLMResp{Error: "polling item not found"}
	}
	sb.WriteString(fmt.Sprintf("# Polling Report: %s (Type: %s, State: %s)\n\n", p.Name, p.Type, p.State))
	logs := a.GetPollingLogs(nodeID)
	sb.WriteString(fmt.Sprintf("Total Recent Polling Logs: %d\n", len(logs)))

	if len(logs) > 0 {
		var isDown bool
		var downStart int64
		var totalDowntimeSec, maxDowntimeSec, totalRecoveredSec float64
		var incidents, ongoing, recoveredCount int

		sorted := make([]datastore.PollingLogEnt, len(logs))
		copy(sorted, logs)
		sort.Slice(sorted, func(i, j int) bool {
			return sorted[i].Time < sorted[j].Time
		})
		minTime := sorted[0].Time
		maxTime := sorted[len(sorted)-1].Time
		totalSpanSec := float64(maxTime-minTime) / 1e9
		if totalSpanSec <= 0 {
			totalSpanSec = 1
		}

		isFailure := func(st string) bool {
			return st == "high" || st == "low" || st == "warn" || st == "error" || st == "down"
		}

		for idx, l := range sorted {
			if isFailure(l.State) {
				if !isDown {
					isDown = true
					downStart = l.Time
				}
			} else if l.State == "repair" || l.State == "normal" || l.State == "up" || l.State == "info" {
				if isDown {
					durSec := float64(l.Time-downStart) / 1e9
					totalDowntimeSec += durSec
					if durSec > maxDowntimeSec {
						maxDowntimeSec = durSec
					}
					totalRecoveredSec += durSec
					recoveredCount++
					incidents++
					isDown = false
				} else if idx == 0 && l.State == "repair" {
					durSec := float64(l.Time-minTime) / 1e9
					if durSec > 0 {
						totalDowntimeSec += durSec
						if durSec > maxDowntimeSec {
							maxDowntimeSec = durSec
						}
						totalRecoveredSec += durSec
						recoveredCount++
						incidents++
					}
				}
			}
		}
		if isDown {
			durSec := float64(maxTime-downStart) / 1e9
			totalDowntimeSec += durSec
			if durSec > maxDowntimeSec {
				maxDowntimeSec = durSec
			}
			incidents++
			ongoing++
		}

		sla := (1.0 - totalDowntimeSec/totalSpanSec) * 100.0
		if sla < 0 {
			sla = 0
		} else if sla > 100 {
			sla = 100
		}
		var mttr float64
		if recoveredCount > 0 {
			mttr = totalRecoveredSec / float64(recoveredCount)
		}

		sb.WriteString("\n## Downtime & SLA Analysis (Polling Logs)\n")
		sb.WriteString(fmt.Sprintf("- SLA (Availability): %.3f%%\n", sla))
		sb.WriteString(fmt.Sprintf("- Total Incidents: %d (Ongoing: %d)\n", incidents, ongoing))
		sb.WriteString(fmt.Sprintf("- MTTR: %.1f sec (%.2f min)\n", mttr, mttr/60.0))
		sb.WriteString(fmt.Sprintf("- Total Downtime: %.1f sec (%.2f min)\n", totalDowntimeSec, totalDowntimeSec/60.0))
		sb.WriteString(fmt.Sprintf("- Max Downtime: %.1f sec (%.2f min)\n\n", maxDowntimeSec, maxDowntimeSec/60.0))
	}

	for i, l := range logs {
		if i >= 30 {
			break
		}
		tStr := time.Unix(0, l.Time).Format(time.RFC3339)
		sb.WriteString(fmt.Sprintf("- Time: %s | State: %s | Result: %v\n", tStr, l.State, formatPollingResultForLLM(l.Result)))
	}

	system := "You are a polling monitoring expert. Analyze the polling report data and explain monitor item health, failure rates, latency issues, SLA performance, and recommended fixes."
	if i18n.GetLang() == "ja" {
		system = "あなたはポーリング監視の専門家です。提示されたポーリングレポートデータ（ダウンタイムとSLA指標含む）を分析し、監視項目の健全性、エラー発生状況、SLA/ダウンタイム、応答遅延の傾向、および推奨される改善策について、必ず日本語で分かりやすく解説・回答してください。"
	}
	return a.llmAsk(sb.String(), system)
}

func (a *App) LLMExplainNetworkReport(id string) *LLMResp {
	var sb strings.Builder
	nw := a.GetNetwork(id)
	sb.WriteString(fmt.Sprintf("# Network Report: %s (IP: %s)\n\n", nw.Name, nw.IP))

	nodes := a.GetNodes()
	count := 0
	for _, n := range nodes {
		count++
		if count <= 30 {
			sb.WriteString(fmt.Sprintf("- Node: %s | IP: %s | State: %s\n", n.Name, n.IP, n.State))
		}
	}

	system := "You are a network subnet and topology analysis expert. Analyze the network report data and explain subnet distribution, network health status, and architecture recommendations."
	if i18n.GetLang() == "ja" {
		system = "あなたはネットワークサブネットおよびトポロジーの専門家です。提示されたネットワークレポートデータを分析し、サブネットごとのノード分布、障害発生状況、およびネットワーク構成上の注意点について、必ず日本語で分かりやすく解説・回答してください。"
	}
	return a.llmAsk(sb.String(), system)
}

func (a *App) LLMExplainPingReport(targetIP string, results []PingRes, tab string) *LLMResp {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# Ping Test Report: Target=%s (Tab: %s)\n\n", targetIP, tab))

	total := len(results)
	if total == 0 {
		return &LLMResp{Error: "no ping test results available"}
	}

	sb.WriteString(fmt.Sprintf("Total Ping Attempts: %d\n", total))

	var successCount, timeoutCount, warnCount, gwCount int
	var minRTT, maxRTT, totalRTT int64
	minRTT = -1

	type sizeStat struct {
		count   int
		totalMs float64
	}
	sizeMap := make(map[int]sizeStat)
	ttlMap := make(map[int]int)
	locMap := make(map[string]int)

	for _, r := range results {
		switch r.Stat {
		case 1:
			successCount++
		case 2:
			timeoutCount++
		case 3:
			warnCount++
		case 4:
			gwCount++
		}

		if r.Stat == 1 || r.Stat == 4 {
			rttMs := float64(r.Time) / (1000 * 1000)
			if minRTT == -1 || r.Time < minRTT {
				minRTT = r.Time
			}
			if r.Time > maxRTT {
				maxRTT = r.Time
			}
			totalRTT += r.Time

			st := sizeMap[r.Size]
			st.count++
			st.totalMs += rttMs
			sizeMap[r.Size] = st
		}

		if r.RecvTTL > 0 {
			ttlMap[r.RecvTTL]++
		}
		if r.Loc != "" {
			locMap[r.Loc]++
		}
	}

	lossRate := float64(timeoutCount) / float64(total) * 100
	sb.WriteString(fmt.Sprintf("Stat Breakdown: Success=%d, Timeout=%d, Warn=%d, GW=%d (Packet Loss Rate: %.1f%%)\n", successCount, timeoutCount, warnCount, gwCount, lossRate))

	validCount := successCount + gwCount
	if validCount > 0 {
		avgRTTMs := (float64(totalRTT) / float64(validCount)) / (1000 * 1000)
		minRTTMs := float64(minRTT) / (1000 * 1000)
		maxRTTMs := float64(maxRTT) / (1000 * 1000)
		sb.WriteString(fmt.Sprintf("RTT (Round Trip Time): Min=%.3f ms, Avg=%.3f ms, Max=%.3f ms\n", minRTTMs, avgRTTMs, maxRTTMs))
	}

	if tab == "linear" && len(sizeMap) > 0 {
		sb.WriteString("\n## Packet Size vs Avg RTT:\n")
		for sz, data := range sizeMap {
			if data.count > 0 {
				avg := data.totalMs / float64(data.count)
				sb.WriteString(fmt.Sprintf("  - Size %d bytes: %d samples, Avg RTT = %.3f ms\n", sz, data.count, avg))
			}
		}
	}

	if tab == "mtr" {
		type hopSummary struct {
			ttl       int
			src       string
			loc       string
			snt       int
			lossCount int
			minRTT    float64
			maxRTT    float64
			totalRTT  float64
			okCount   int
		}
		hopMap := make(map[int]*hopSummary)
		for _, r := range results {
			ttl := r.SendTTL
			hs, ok := hopMap[ttl]
			if !ok {
				hs = &hopSummary{ttl: ttl, minRTT: -1}
				hopMap[ttl] = hs
			}
			hs.snt++
			if r.RecvSrc != "" {
				hs.src = r.RecvSrc
			}
			if r.Loc != "" {
				hs.loc = r.Loc
			}
			if r.Stat == 1 || r.Stat == 4 {
				rttMs := float64(r.Time) / (1000 * 1000)
				hs.okCount++
				hs.totalRTT += rttMs
				if hs.minRTT == -1 || rttMs < hs.minRTT {
					hs.minRTT = rttMs
				}
				if rttMs > hs.maxRTT {
					hs.maxRTT = rttMs
				}
			} else {
				hs.lossCount++
			}
		}

		sb.WriteString("\n## MTR Hop-by-Hop Breakdown:\n")
		for ttl := 1; ttl <= 32; ttl++ {
			if hs, ok := hopMap[ttl]; ok {
				lossPct := float64(hs.lossCount) / float64(hs.snt) * 100
				avgMs := 0.0
				if hs.okCount > 0 {
					avgMs = hs.totalRTT / float64(hs.okCount)
				}
				ipStr := hs.src
				if ipStr == "" {
					ipStr = "No Response (*)"
				}
				sb.WriteString(fmt.Sprintf("  - Hop %d [%s] Loc: %s | Snt: %d | Loss: %.1f%% (%d/%d) | Min: %.2f ms | Avg: %.2f ms | Max: %.2f ms\n",
					hs.ttl, ipStr, hs.loc, hs.snt, lossPct, hs.lossCount, hs.snt, hs.minRTT, avgMs, hs.maxRTT))
			}
		}
	}

	if tab == "world" && len(locMap) > 0 {
		sb.WriteString("\n## Response Locations / Hops:\n")
		for loc, cnt := range locMap {
			sb.WriteString(fmt.Sprintf("  - %s: %d responses\n", loc, cnt))
		}
	}

	sb.WriteString("\n## Sample Log Entries (Up to 40):\n")
	for i, r := range results {
		if i >= 40 {
			break
		}
		tStr := time.Unix(r.TimeStamp, 0).Format(time.RFC3339)
		rttMs := float64(r.Time) / (1000 * 1000)
		sb.WriteString(fmt.Sprintf("- Time: %s | Stat: %d | RTT: %.3f ms | Size: %d | SendTTL: %d | RecvTTL: %d | RecvSrc: %s | Loc: %s\n", tStr, r.Stat, rttMs, r.Size, r.SendTTL, r.RecvTTL, r.RecvSrc, r.Loc))
	}

	system := "You are a network diagnostic and Ping/Smokeping performance analysis expert. Analyze the provided Ping report data (Tab: %s) and explain network responsiveness, packet loss rate, jitter/latency trends, route or packet size impacts, potential network issues, and recommended actions."
	if i18n.GetLang() == "ja" {
		system = "あなたはネットワーク診断およびPing/Smokeping品質解析の専門家です。提示されたPingテストデータ（表示タブ: %s）を分析し、ネットワーク応答性、パケットロス率、ジッター・レイテンシの傾向、経路やパケットサイズによる影響、および考えられる問題点と推奨対策について、必ず日本語で分かりやすく解説・回答してください。"
	}
	return a.llmAsk(sb.String(), fmt.Sprintf(system, tab))
}
