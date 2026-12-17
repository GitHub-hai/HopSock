package sshchain

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"

	"hopsock/internal/config"
)

func genTestPublicKey(t *testing.T) (ssh.Signer, ssh.PublicKey) {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate ed25519 key: %v", err)
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatalf("create ssh signer: %v", err)
	}
	return signer, signer.PublicKey()
}

func startCustomKeySSHServer(t *testing.T, signer ssh.Signer, addr string) net.Listener {
	t.Helper()
	srvCfg := &ssh.ServerConfig{
		PasswordCallback: func(c ssh.ConnMetadata, pass []byte) (*ssh.Permissions, error) {
			if c.User() == "u1" && string(pass) == "pw1" {
				return nil, nil
			}
			return nil, errors.New("bad creds")
		},
	}
	srvCfg.AddHostKey(signer)

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		t.Skipf("cannot bind %s: %v", addr, err)
	}
	t.Cleanup(func() { _ = ln.Close() })

	go func() {
		for {
			raw, acceptErr := ln.Accept()
			if acceptErr != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				sc, chans, reqs, hsErr := ssh.NewServerConn(conn, srvCfg)
				if hsErr != nil {
					return
				}
				go ssh.DiscardRequests(reqs)
				go func() {
					for ch := range chans {
						_ = ch.Reject(ssh.Prohibited, "disabled")
					}
				}()
				_ = sc.Wait()
			}(raw)
		}
	}()
	return ln
}

func TestKnownHostsAppendReplaceListAndRemove(t *testing.T) {
	khPath := filepath.Join(t.TempDir(), "known_hosts")

	_, keyA := genTestPublicKey(t)
	_, keyB := genTestPublicKey(t)
	_, keyC := genTestPublicKey(t)
	fpA := ssh.FingerprintSHA256(keyA)
	fpB := ssh.FingerprintSHA256(keyB)
	fpC := ssh.FingerprintSHA256(keyC)

	cb := NewTOFUHostKeyCallback(khPath, nil)
	addr := "1.1.1.1:3122"
	remote := &net.TCPAddr{IP: net.ParseIP("1.1.1.1"), Port: 3122}

	// 1. First TOFU pins keyA
	if err := cb(addr, remote, keyA); err != nil {
		t.Fatalf("initial TOFU failed: %v", err)
	}

	// 2. keyB on same IP:Port fails with HostKeyMismatchError
	err := cb(addr, remote, keyB)
	var mismatch *HostKeyMismatchError
	if !errors.As(err, &mismatch) {
		t.Fatalf("expected HostKeyMismatchError, got: %v", err)
	}
	if mismatch.NormalizedHost != "[1.1.1.1]:3122" || mismatch.GotFingerprint != fpB || mismatch.KeyType == "" || mismatch.Key == nil {
		t.Fatalf("unexpected mismatch metadata: %+v", mismatch)
	}
	if len(mismatch.ExistingFingerprints) != 1 || mismatch.ExistingFingerprints[0] != fpA {
		t.Fatalf("expected existing [%s], got %v", fpA, mismatch.ExistingFingerprints)
	}

	// 3. AppendKnownHostKey makes A & B coexist, idempotent on repeat, still rejects C
	if err := AppendKnownHostKey(khPath, mismatch.NormalizedHost, mismatch.Key); err != nil {
		t.Fatalf("AppendKnownHostKey failed: %v", err)
	}
	if err := AppendKnownHostKey(khPath, mismatch.NormalizedHost, mismatch.Key); err != nil {
		t.Fatalf("idempotent AppendKnownHostKey failed: %v", err)
	}
	if err := cb(addr, remote, keyB); err != nil {
		t.Fatalf("expected keyB allowed after append: %v", err)
	}
	if err := cb(addr, remote, keyA); err != nil {
		t.Fatalf("expected keyA still allowed after append: %v", err)
	}
	if err := cb(addr, remote, keyC); !errors.As(err, &mismatch) {
		t.Fatalf("expected keyC rejected after A+B append, got: %v", err)
	}
	if len(mismatch.ExistingFingerprints) != 2 {
		t.Fatalf("expected 2 existing fingerprints for keyC mismatch, got %v", mismatch.ExistingFingerprints)
	}

	entries, err := ListKnownHosts(khPath)
	if err != nil {
		t.Fatalf("ListKnownHosts failed: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 deduplicated entries, got %+v", entries)
	}

	// 4. ReplaceKnownHostKey removes A & B and pins C only
	if err := ReplaceKnownHostKey(khPath, "[1.1.1.1]:3122", keyC); err != nil {
		t.Fatalf("ReplaceKnownHostKey failed: %v", err)
	}
	if err := cb(addr, remote, keyC); err != nil {
		t.Fatalf("expected keyC allowed after replace: %v", err)
	}
	if err := cb(addr, remote, keyA); err == nil {
		t.Fatal("expected old keyA rejected after replace")
	}
	if err := cb(addr, remote, keyB); err == nil {
		t.Fatal("expected old keyB rejected after replace")
	}

	entries, err = ListKnownHosts(khPath)
	if err != nil {
		t.Fatalf("ListKnownHosts after replace failed: %v", err)
	}
	if len(entries) != 1 || entries[0].Fingerprint != fpC {
		t.Fatalf("expected only fpC after replace, got %+v", entries)
	}

	// 5. RemoveKnownHostKey removes specific entry
	if err := RemoveKnownHostKey(khPath, "[1.1.1.1]:3122", fpC); err != nil {
		t.Fatalf("RemoveKnownHostKey failed: %v", err)
	}
	entries, err = ListKnownHosts(khPath)
	if err != nil {
		t.Fatalf("ListKnownHosts after remove failed: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected 0 entries after remove, got %+v", entries)
	}

	// 6. Reject malformed host patterns containing newlines/whitespace/commas
	for _, bad := range []string{"", "1.1.1.1\n2.2.2.2", "1.1.1.1 2.2.2.2", "1.1.1.1,2.2.2.2"} {
		if err := AppendKnownHostKey(khPath, bad, keyA); err == nil {
			t.Fatalf("expected AppendKnownHostKey to reject %q", bad)
		}
		if err := ReplaceKnownHostKey(khPath, bad, keyA); err == nil {
			t.Fatalf("expected ReplaceKnownHostKey to reject %q", bad)
		}
	}
}

func TestKnownHostsAppendWithoutTrailingNewlineAndMultiHostLine(t *testing.T) {
	khPath := filepath.Join(t.TempDir(), "known_hosts")
	_, keyA := genTestPublicKey(t)
	_, keyB := genTestPublicKey(t)
	_, keyC := genTestPublicKey(t)

	// Multi-host line without trailing newline + comment line
	multiLine := knownhosts.Line([]string{"[10.0.0.1]:2222", "[10.0.0.2]:2222"}, keyA)
	seed := "# keep this comment\n" + multiLine // intentionally no trailing \n
	if err := os.WriteFile(khPath, []byte(seed), 0o600); err != nil {
		t.Fatalf("write seed known_hosts: %v", err)
	}

	// Append keyB to 10.0.0.3:2222 -> must insert leading \n before appending
	if err := AppendKnownHostKey(khPath, "10.0.0.3:2222", keyB); err != nil {
		t.Fatalf("AppendKnownHostKey without trailing newline failed: %v", err)
	}
	entries, err := ListKnownHosts(khPath)
	if err != nil {
		t.Fatalf("ListKnownHosts failed: %v", err)
	}
	if len(entries) != 3 {
		t.Fatalf("expected 3 entries across 2 lines, got %+v", entries)
	}

	// Replace only [10.0.0.1]:2222 with keyC -> [10.0.0.2]:2222 and comment must stay intact
	if err := ReplaceKnownHostKey(khPath, "[10.0.0.1]:2222", keyC); err != nil {
		t.Fatalf("ReplaceKnownHostKey on multi-host line failed: %v", err)
	}
	raw, err := os.ReadFile(khPath)
	if err != nil {
		t.Fatalf("read known_hosts: %v", err)
	}
	content := string(raw)
	if !strings.Contains(content, "# keep this comment") {
		t.Fatalf("expected comment preserved, got:\n%s", content)
	}

	cb := NewTOFUHostKeyCallback(khPath, nil)
	if err := cb("10.0.0.2:2222", &net.TCPAddr{IP: net.ParseIP("10.0.0.2"), Port: 2222}, keyA); err != nil {
		t.Fatalf("expected 10.0.0.2:2222 keyA preserved: %v", err)
	}
	if err := cb("10.0.0.1:2222", &net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 2222}, keyC); err != nil {
		t.Fatalf("expected 10.0.0.1:2222 updated to keyC: %v", err)
	}
}

func TestProbeWithLogReasonPreservesHostKeyMismatchError(t *testing.T) {
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)

	signerA, _ := genTestPublicKey(t)
	signerB, _ := genTestPublicKey(t)

	lnA := startCustomKeySSHServer(t, signerA, "127.0.0.1:0")
	addr := lnA.Addr().String()
	host, portStr, _ := net.SplitHostPort(addr)
	var port int
	_, _ = fmt.Sscanf(portStr, "%d", &port)

	hops := []config.HopConfig{
		{ID: "h1", Host: host, Port: port, Username: "u1", AuthType: config.AuthPassword, Password: "pw1"},
	}

	// First probe pins signerA
	if _, _, err := ProbeWithLogReason(context.Background(), hops, 3*time.Second); err != nil {
		t.Fatalf("initial ProbeWithLogReason failed: %v", err)
	}
	_ = lnA.Close()

	// Rebind same host:port with signerB -> ProbeWithLogReason must wrap *HostKeyMismatchError with HopIndex=1
	lnB := startCustomKeySSHServer(t, signerB, addr)
	defer lnB.Close()

	_, reason, err := ProbeWithLogReason(context.Background(), hops, 3*time.Second)
	if err == nil {
		t.Fatal("expected ProbeWithLogReason to fail on host key mismatch")
	}
	if reason != "ssh host key mismatch (possible MITM)" {
		t.Fatalf("unexpected logReason: %q", reason)
	}
	var mismatch *HostKeyMismatchError
	if !errors.As(err, &mismatch) {
		t.Fatalf("expected wrapped *HostKeyMismatchError, got: %T (%v)", err, err)
	}
	if mismatch.HopIndex != 1 {
		t.Fatalf("expected HopIndex=1, got %d", mismatch.HopIndex)
	}
}
