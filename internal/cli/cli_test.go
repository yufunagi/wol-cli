package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"wol/internal/wol"
)

type sentCall struct {
	mac       string
	broadcast string
	port      int
	ifaceName string
}

func newTestRunner(t *testing.T) (*Runner, *bytes.Buffer, *bytes.Buffer, *[]sentCall) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	var calls []sentCall
	r := &Runner{
		Stdout: &stdout,
		Stderr: &stderr,
		Send: func(mac [6]byte, broadcastIP string, port int, ifaceName string) error {
			calls = append(calls, sentCall{
				mac:       wol.FormatMAC(mac),
				broadcast: broadcastIP,
				port:      port,
				ifaceName: ifaceName,
			})
			return nil
		},
	}
	return r, &stdout, &stderr, &calls
}

func TestCLIEndToEnd(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.toml")

	// 1. Add target with interface
	r, stdout, stderr, _ := newTestRunner(t)
	code := r.Execute([]string{"-c", cfgPath, "add", "main-pc", "aa-bb-cc-dd-ee-ff", "-p", "7", "-b", "192.168.1.255", "-i", "Ethernet", "-d", "My Desktop"})
	if code != 0 {
		t.Fatalf("add failed (code=%d): stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Added target \"main-pc\"") || !strings.Contains(stdout.String(), "iface: Ethernet") {
		t.Errorf("unexpected add output: %s", stdout.String())
	}

	// 2. Duplicate add without --force fails
	r, _, stderr, _ = newTestRunner(t)
	if code := r.Execute([]string{"-c", cfgPath, "add", "main-pc", "11:22:33:44:55:66"}); code == 0 {
		t.Fatalf("expected duplicate add to fail")
	}
	if !strings.Contains(stderr.String(), "already exists") {
		t.Errorf("unexpected stderr: %s", stderr.String())
	}

	// 3. List targets
	r, stdout, stderr, _ = newTestRunner(t)
	if code := r.Execute([]string{"--config", cfgPath, "list"}); code != 0 {
		t.Fatalf("list failed (code=%d): stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "main-pc") || !strings.Contains(stdout.String(), "AA:BB:CC:DD:EE:FF") {
		t.Errorf("unexpected list output:\n%s", stdout.String())
	}

	// 4. Send by alias directly: wol main-pc
	r, stdout, stderr, calls := newTestRunner(t)
	if code := r.Execute([]string{"-c", cfgPath, "main-pc"}); code != 0 {
		t.Fatalf("send failed (code=%d): stderr=%s", code, stderr.String())
	}
	if len(*calls) != 1 {
		t.Fatalf("expected 1 send call, got %d", len(*calls))
	}
	got := (*calls)[0]
	if got.mac != "AA:BB:CC:DD:EE:FF" || got.broadcast != "192.168.1.255" || got.port != 7 || got.ifaceName != "Ethernet" {
		t.Errorf("unexpected send call: %+v", got)
	}
	if !strings.Contains(stdout.String(), "Sent magic packet to main-pc") || !strings.Contains(stdout.String(), "[iface: Ethernet]") {
		t.Errorf("unexpected send output: %s", stdout.String())
	}

	// 4b. Direct send with unregistered MAC and -i override
	r, stdout, stderr, calls = newTestRunner(t)
	if code := r.Execute([]string{"-c", cfgPath, "11-22-33-44-55-66", "-p", "9", "-i", "Wi-Fi"}); code != 0 {
		t.Fatalf("direct MAC send failed (code=%d): stderr=%s", code, stderr.String())
	}
	if len(*calls) != 1 {
		t.Fatalf("expected 1 direct send call, got %d", len(*calls))
	}
	direct := (*calls)[0]
	if direct.mac != "11:22:33:44:55:66" || direct.broadcast != wol.DefaultBroadcast || direct.port != 9 || direct.ifaceName != "Wi-Fi" {
		t.Errorf("unexpected direct send call: %+v", direct)
	}
	if !strings.Contains(stdout.String(), "Sent magic packet to 11:22:33:44:55:66 via 255.255.255.255:9 [iface: Wi-Fi]") {
		t.Errorf("unexpected direct send output: %s", stdout.String())
	}

	// 5. Send with port override & dry-run
	r, stdout, stderr, calls = newTestRunner(t)
	if code := r.Execute([]string{"-c", cfgPath, "main-pc", "-p", "9", "--dry-run"}); code != 0 {
		t.Fatalf("dry-run failed (code=%d): stderr=%s", code, stderr.String())
	}
	if len(*calls) != 0 {
		t.Fatalf("expected 0 send calls during dry-run, got %d", len(*calls))
	}
	if !strings.Contains(stdout.String(), "[dry-run]") || !strings.Contains(stdout.String(), ":9") {
		t.Errorf("unexpected dry-run output: %s", stdout.String())
	}

	// 6. Unknown target shows available targets
	r, _, stderr, _ = newTestRunner(t)
	if code := r.Execute([]string{"-c", cfgPath, "unknown-pc"}); code == 0 {
		t.Fatalf("expected unknown target to fail")
	}
	if !strings.Contains(stderr.String(), "Available targets: main-pc") {
		t.Errorf("expected available targets hint, got: %s", stderr.String())
	}

	// 7. Reserved name rejected
	r, _, stderr, _ = newTestRunner(t)
	if code := r.Execute([]string{"-c", cfgPath, "add", "list", "AA:BB:CC:DD:EE:FF"}); code == 0 {
		t.Fatalf("expected reserved name to fail")
	}
	if !strings.Contains(stderr.String(), "reserved") {
		t.Errorf("unexpected stderr: %s", stderr.String())
	}

	// 8. Remove target
	r, stdout, stderr, _ = newTestRunner(t)
	if code := r.Execute([]string{"-c", cfgPath, "remove", "main-pc"}); code != 0 {
		t.Fatalf("remove failed (code=%d): stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Removed target \"main-pc\"") {
		t.Errorf("unexpected remove output: %s", stdout.String())
	}
}
