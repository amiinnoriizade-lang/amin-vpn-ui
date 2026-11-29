package xray

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"syscall"
)

func testManager(t *testing.T, cfg map[string]interface{}) *ConfigManager {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	data, err := json.Marshal(cfg)
	if err != nil { t.Fatal(err) }
	if err := os.WriteFile(path, data, 0600); err != nil { t.Fatal(err) }
	return &ConfigManager{Path: path, XrayBinary: "/missing/xray", Service: "xray"}
}

func TestListInbounds(t *testing.T) {
	m := testManager(t, map[string]interface{}{"inbounds": []interface{}{map[string]interface{}{"tag":"edge","protocol":"vless","port":443}}})
	got, err := m.ListInbounds()
	if err != nil { t.Fatal(err) }
	if len(got) != 1 || got[0]["tag"] != "edge" { t.Fatalf("unexpected inbounds: %#v", got) }
}

func TestAddInboundRejectsInvalidInputBeforeTouchingConfig(t *testing.T) {
	m := testManager(t, map[string]interface{}{"inbounds": []interface{}{}})
	err := m.AddInbound(Inbound{Tag:"bad tag", Port:443, Protocol:"vless", Settings:map[string]interface{}{"clients":[]interface{}{}}})
	if err == nil { t.Fatal("expected invalid tag error") }
	err = m.AddInbound(Inbound{Tag:"valid", Port:70000, Protocol:"vless", Settings:map[string]interface{}{"clients":[]interface{}{}}})
	if err == nil { t.Fatal("expected invalid port error") }
	err = m.AddInbound(Inbound{Tag:"valid", Port:443, Protocol:"ftp", Settings:map[string]interface{}{}})
	if err == nil { t.Fatal("expected unsupported protocol error") }
	got, readErr := m.ListInbounds()
	if readErr != nil { t.Fatal(readErr) }
	if len(got) != 0 { t.Fatalf("invalid requests changed config: %#v", got) }
}

func TestAddClientRequiresProtocolCredential(t *testing.T) {
	m := testManager(t, map[string]interface{}{"inbounds": []interface{}{
		map[string]interface{}{"tag":"vless-in","protocol":"vless","settings":map[string]interface{}{"clients":[]interface{}{}}},
	}})
	err := m.AddClient("vless-in", map[string]interface{}{"email":"test-user"})
	if err == nil { t.Fatal("expected UUID validation error") }
}

func TestAddClientValidatesUUIDAndDuplicateCredentials(t *testing.T) {
	base := map[string]interface{}{"inbounds": []interface{}{
		map[string]interface{}{"tag":"vless-in","protocol":"vless","settings":map[string]interface{}{"clients":[]interface{}{
			map[string]interface{}{"email":"existing","id":"00000000-0000-4000-8000-000000000001"},
		}}},
	}}
	m := testManager(t, base)
	if err := m.AddClient("vless-in", map[string]interface{}{"email":"bad-id","id":"not-a-uuid"}); err == nil { t.Fatal("expected malformed UUID to be rejected") }
	if err := m.AddClient("vless-in", map[string]interface{}{"email":"duplicate-id","id":"00000000-0000-4000-8000-000000000001"}); err == nil { t.Fatal("expected duplicate UUID to be rejected") }
	if err := m.AddClient("vless-in", map[string]interface{}{"email":"bad email","id":"00000000-0000-4000-8000-000000000002"}); err == nil { t.Fatal("expected whitespace in email to be rejected") }
}
func TestDeleteMissingInbound(t *testing.T) {
	m := testManager(t, map[string]interface{}{"inbounds": []interface{}{}})
	err := m.DeleteInbound("not-found")
	if !errors.Is(err, os.ErrNotExist) { t.Fatalf("expected not-exist, got %v", err) }
}

func TestAddClientRejectsUnknownFields(t *testing.T) {
	m := testManager(t, map[string]interface{}{"inbounds": []interface{}{}})
	err := m.AddClient("in", map[string]interface{}{"email":"x","shell":"rm -rf /"})
	if err == nil { t.Fatal("expected unknown field error") }
}

func TestPreserveFileMetadata(t *testing.T) {
	dir := t.TempDir()
	originalPath := filepath.Join(dir, "original.json")
	stagedPath := filepath.Join(dir, "staged.json")
	if err := os.WriteFile(originalPath, []byte("{}"), 0640); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(originalPath, 0640); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(originalPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stagedPath, []byte("{\"inbounds\":[]}"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := preserveFileMetadata(stagedPath, info); err != nil {
		t.Fatal(err)
	}
	got, err := os.Stat(stagedPath)
	if err != nil {
		t.Fatal(err)
	}
	if got.Mode().Perm() != info.Mode().Perm() {
		t.Fatalf("permissions not preserved: got %04o want %04o", got.Mode().Perm(), info.Mode().Perm())
	}
	want, ok := info.Sys().(*syscall.Stat_t)
	if !ok { t.Fatal("original metadata is not syscall.Stat_t") }
	have, ok := got.Sys().(*syscall.Stat_t)
	if !ok { t.Fatal("staged metadata is not syscall.Stat_t") }
	if have.Uid != want.Uid || have.Gid != want.Gid {
		t.Fatalf("ownership not preserved: got %d:%d want %d:%d", have.Uid, have.Gid, want.Uid, want.Gid)
	}
}


func TestUpdateClientPreservesCredentialsAndWritesExpiryMetadata(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	original := map[string]interface{}{"inbounds": []interface{}{
		map[string]interface{}{"tag":"edge","protocol":"vless","settings":map[string]interface{}{"clients":[]interface{}{
			map[string]interface{}{"email":"amin-user","id":"00000000-0000-4000-8000-000000000001","flow":"xtls-rprx-vision"},
		}}},
	}}
	data, err := json.Marshal(original)
	if err != nil { t.Fatal(err) }
	if err := os.WriteFile(path, data, 0600); err != nil { t.Fatal(err) }
	binDir := filepath.Join(dir, "bin")
	if err := os.Mkdir(binDir, 0700); err != nil { t.Fatal(err) }
	marker := filepath.Join(dir, "systemctl-called")
	xrayScript := filepath.Join(binDir, "xray")
	if err := os.WriteFile(xrayScript, []byte("#!/bin/sh\\nexit 0\\n"), 0700); err != nil { t.Fatal(err) }
	systemctlScript := filepath.Join(binDir, "systemctl")
	if err := os.WriteFile(systemctlScript, []byte("#!/bin/sh\\necho called >> \"$SYSTEMCTL_MARKER\"\\nexit 0\\n"), 0700); err != nil { t.Fatal(err) }
	t.Setenv("SYSTEMCTL_MARKER", marker)
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	m := &ConfigManager{Path:path, XrayBinary:filepath.Join(binDir,"xray"), Service:"xray"}
	if err := m.UpdateClient("edge","amin-user",map[string]interface{}{"email":"amin-user","expiryTime":float64(1800000000000)}); err != nil { t.Fatal(err) }
	got, err := m.ListInbounds()
	if err != nil { t.Fatal(err) }
	settings := got[0]["settings"].(map[string]interface{})
	clients := settings["clients"].([]interface{})
	client := clients[0].(map[string]interface{})
	if client["id"] != "00000000-0000-4000-8000-000000000001" { t.Fatalf("credential was not preserved: %#v", client) }
	if client["flow"] != "xtls-rprx-vision" { t.Fatalf("flow was not preserved: %#v", client) }
	if client["expiryTime"] != float64(1800000000000) { t.Fatalf("expiry metadata missing: %#v", client) }
	if _, err := os.Stat(marker); !os.IsNotExist(err) { t.Fatalf("metadata-only expiry update unexpectedly restarted Xray; marker stat err=%v", err) }
}

func TestUpdateClientRejectsCredentialMutationAndUnknownFields(t *testing.T) {
	m := testManager(t, map[string]interface{}{"inbounds": []interface{}{
		map[string]interface{}{"tag":"edge","protocol":"vless","settings":map[string]interface{}{"clients":[]interface{}{
			map[string]interface{}{"email":"amin-user","id":"00000000-0000-4000-8000-000000000001"},
		}}},
	}})
	if err := m.UpdateClient("edge","amin-user",map[string]interface{}{"email":"other-user"}); err == nil { t.Fatal("expected email mutation to be rejected") }
	if err := m.UpdateClient("edge","amin-user",map[string]interface{}{"enable":false}); err == nil { t.Fatal("expected unsupported enable field to be rejected") }
	if err := m.UpdateClient("edge","missing-user",map[string]interface{}{"expiryTime":float64(1000)}); !errors.Is(err, os.ErrNotExist) { t.Fatalf("expected missing client error, got %v", err) }
}


func TestParseXrayStatsReturnsTrafficAndOnlineUsers(t *testing.T) {
	raw := []byte(`{"stat":[
		{"name":"user>>>amin-user>>>traffic>>>uplink","value":"1200"},
		{"name":"user>>>amin-user>>>traffic>>>downlink","value":"3400"},
		{"name":"user>>>amin-user>>>online","value":"1"},
		{"name":"user>>>offline-user>>>traffic>>>uplink","value":55},
		{"name":"inbound>>>edge>>>traffic>>>uplink","value":"999"}
	]}`)
	clients, online, err := parseXrayStats(raw)
	if err != nil { t.Fatal(err) }
	if len(clients)!=2 { t.Fatalf("expected two users with traffic, got %#v",clients) }
	found:=false
	for _, client:=range clients {
		if client.Email=="amin-user" {
			found=true
			if client.Up!=1200 || client.Down!=3400 { t.Fatalf("unexpected traffic counters: %#v",client) }
		}
	}
	if !found { t.Fatalf("amin-user stats missing: %#v",clients) }
	if len(online)!=1 || online[0]!="amin-user" { t.Fatalf("unexpected online users: %#v",online) }
}
