package backend

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/twsnmp/twsnmpfk/datastore"
	"golang.org/x/crypto/ssh"
)

// ExecResult represents the output of an SSH command execution on a single node.
type ExecResult struct {
	NodeID   string `json:"NodeID"`
	NodeName string `json:"NodeName"`
	IP       string `json:"IP"`
	ExitCode int    `json:"ExitCode"`
	Output   string `json:"Output"`
	Error    string `json:"Error,omitempty"`
	RTTMs    int64  `json:"RTTMs"`
	OK       bool   `json:"OK"`
}

// ResolveSSHConfig builds an ssh.ClientConfig using twsnmpfk's system SSH key,
// node password, and TOFU host public key verification.
func ResolveSSHConfig(node *datastore.NodeEnt, timeout time.Duration) (*ssh.ClientConfig, error) {
	if node == nil {
		return nil, fmt.Errorf("node is nil")
	}
	user := node.SSHUser
	if user == "" {
		user = node.User
	}
	if user == "" {
		user = "root"
	}

	var auth []ssh.AuthMethod
	if privPEM := datastore.GetPrivateKey(true); len(privPEM) > 0 {
		if signer, err := ssh.ParsePrivateKey(privPEM); err == nil {
			auth = append(auth, ssh.PublicKeys(signer))
		}
	}
	pw := node.SSHPassword
	if pw == "" {
		pw = node.Password
	}
	if pw != "" {
		auth = append(auth,
			ssh.Password(pw),
			ssh.KeyboardInteractive(func(_, _ string, questions []string, _ []bool) ([]string, error) {
				answers := make([]string, len(questions))
				for i := range questions {
					answers[i] = pw
				}
				return answers, nil
			}),
		)
	}
	if len(auth) == 0 {
		return nil, fmt.Errorf("no SSH authentication method available (set SSH key or password)")
	}
	if timeout <= 0 {
		timeout = 10 * time.Second
	}

	var hostKeyCallback ssh.HostKeyCallback
	if strings.TrimSpace(node.PublicKey) != "" {
		pubkey, _, _, _, err := ssh.ParseAuthorizedKey([]byte(node.PublicKey))
		if err != nil {
			return nil, fmt.Errorf("invalid node SSH host public key: %w", err)
		}
		hostKeyCallback = ssh.FixedHostKey(pubkey)
	} else {
		hostKeyCallback = func(_ string, _ net.Addr, key ssh.PublicKey) error {
			pubKey := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(key)))
			node.PublicKey = pubKey
			if node.ID != "" {
				if existing := datastore.GetNode(node.ID); existing != nil {
					if existing.PublicKey != pubKey {
						existing.PublicKey = pubKey
						_ = datastore.UpdateNode(existing)
					}
				} else if nw := datastore.GetNetwork(node.ID); nw != nil {
					if nw.PublicKey != pubKey {
						nw.PublicKey = pubKey
						_ = datastore.UpdateNetwork(nw)
					}
				}
			}
			return nil
		}
	}

	return &ssh.ClientConfig{
		User:            user,
		Auth:            auth,
		Timeout:         timeout,
		HostKeyCallback: hostKeyCallback,
	}, nil
}

// ExecuteSSHCommand runs a command over SSH against a single node.
func ExecuteSSHCommand(ctx context.Context, node *datastore.NodeEnt, cmd string, port int, timeoutSec int) ExecResult {
	res := ExecResult{
		ExitCode: -1,
	}
	if node == nil {
		res.Error = "node is nil"
		return res
	}
	res.NodeID = node.ID
	res.NodeName = node.Name
	res.IP = node.IP
	if node.IP == "" {
		res.Error = "missing node IP"
		return res
	}
	if strings.TrimSpace(cmd) == "" {
		res.Error = "empty command"
		return res
	}
	if port <= 0 || port > 65535 {
		port = 22
	}
	if timeoutSec <= 0 {
		timeoutSec = 15
	}
	timeout := time.Duration(timeoutSec) * time.Second

	cfg, err := ResolveSSHConfig(node, timeout)
	if err != nil {
		res.Error = err.Error()
		return res
	}

	target := net.JoinHostPort(node.IP, strconv.Itoa(port))
	start := time.Now()
	dialer := net.Dialer{Timeout: timeout}
	conn, err := dialer.DialContext(ctx, "tcp", target)
	if err != nil {
		res.RTTMs = time.Since(start).Milliseconds()
		res.Error = fmt.Sprintf("connect failed: %v", err)
		return res
	}

	c, chans, reqs, err := ssh.NewClientConn(conn, target, cfg)
	if err != nil {
		_ = conn.Close()
		res.RTTMs = time.Since(start).Milliseconds()
		res.Error = fmt.Sprintf("handshake failed: %v", err)
		return res
	}
	client := ssh.NewClient(c, chans, reqs)
	defer client.Close()

	session, err := client.NewSession()
	if err != nil {
		res.RTTMs = time.Since(start).Milliseconds()
		res.Error = fmt.Sprintf("session failed: %v", err)
		return res
	}
	defer session.Close()

	out, err := session.CombinedOutput(cmd)
	res.RTTMs = time.Since(start).Milliseconds()
	res.Output = string(out)
	if err != nil {
		if exitErr, ok := err.(*ssh.ExitError); ok {
			res.ExitCode = exitErr.ExitStatus()
			res.Error = err.Error()
		} else {
			res.Error = err.Error()
		}
		return res
	}
	res.ExitCode = 0
	res.OK = true
	return res
}

// BatchExecuteSSH runs an SSH command concurrently across multiple nodes with bounded parallelism.
func BatchExecuteSSH(ctx context.Context, nodes []*datastore.NodeEnt, cmd string, port int, timeoutSec int, concurrency int) []ExecResult {
	if concurrency <= 0 {
		concurrency = 5
	}
	results := make([]ExecResult, len(nodes))
	sem := make(chan struct{}, concurrency)
	var wg sync.WaitGroup

	for i, n := range nodes {
		wg.Add(1)
		go func(idx int, node *datastore.NodeEnt) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				results[idx] = ExecResult{
					NodeID:   node.ID,
					NodeName: node.Name,
					IP:       node.IP,
					ExitCode: -1,
					Error:    ctx.Err().Error(),
				}
				return
			}
			results[idx] = ExecuteSSHCommand(ctx, node, cmd, port, timeoutSec)
		}(i, n)
	}
	wg.Wait()
	return results
}

// HashContent returns the hex-encoded SHA-256 hash of content.
func HashContent(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

// ComputeLineDiff returns a compact line-by-line diff between oldText and newText.
func ComputeLineDiff(oldText, newText string) string {
	oldLines := strings.Split(strings.ReplaceAll(oldText, "\r\n", "\n"), "\n")
	newLines := strings.Split(strings.ReplaceAll(newText, "\r\n", "\n"), "\n")

	m, n := len(oldLines), len(newLines)
	if m*n > 2_000_000 {
		return fmt.Sprintf("config changed (old lines: %d, new lines: %d)", m, n)
	}

	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}
	for i := m - 1; i >= 0; i-- {
		for j := n - 1; j >= 0; j-- {
			if oldLines[i] == newLines[j] {
				dp[i][j] = dp[i+1][j+1] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}

	var out strings.Builder
	i, j := 0, 0
	for i < m && j < n {
		if oldLines[i] == newLines[j] {
			i++
			j++
		} else if dp[i+1][j] >= dp[i][j+1] {
			fmt.Fprintf(&out, "- %s\n", oldLines[i])
			i++
		} else {
			fmt.Fprintf(&out, "+ %s\n", newLines[j])
			j++
		}
	}
	for ; i < m; i++ {
		fmt.Fprintf(&out, "- %s\n", oldLines[i])
	}
	for ; j < n; j++ {
		fmt.Fprintf(&out, "+ %s\n", newLines[j])
	}
	return strings.TrimSpace(out.String())
}
