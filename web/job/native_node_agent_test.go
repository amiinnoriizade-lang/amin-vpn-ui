package job

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mhsanaei/3x-ui/v2/database/model"
)

func TestNativeInboundIDIsStableAndPositive(t *testing.T) {
	a := nativeInboundID("amin-test-vless-10085")
	b := nativeInboundID("amin-test-vless-10085")
	c := nativeInboundID("amin-test-vless-10086")
	if a <= 0 {
		t.Fatalf("expected positive id, got %d", a)
	}
	if a != b {
		t.Fatalf("same tag produced different ids: %d != %d", a, b)
	}
	if a == c {
		t.Fatalf("different tags collided: %d", a)
	}
}


func TestNativeClientEnabledDefaultsAndHonorsExplicitValue(t *testing.T) {
	if !nativeClientEnabled(nil) {
		t.Fatal("missing enable field must default to enabled")
	}
	enabled := true
	if !nativeClientEnabled(&enabled) {
		t.Fatal("explicit enabled client was marked disabled")
	}
	disabled := false
	if nativeClientEnabled(&disabled) {
		t.Fatal("explicit disabled client was marked enabled")
	}
}

func TestNativeAgentRequestsUseBearerAndExpectedRoutes(t *testing.T) {
	const token = "test-node-token-with-sufficient-length"
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if got := r.Header.Get("Authorization"); got != "Bearer "+token {
			t.Errorf("authorization = %q, want bearer token", got)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/inbounds":
			_, _ = w.Write([]byte(`{"success":true,"obj":[{"tag":"test-inbound","port":10085,"protocol":"vless","settings":{"clients":[{"email":"test-user","id":"00000000-0000-4000-8000-000000000001","expiryTime":1800000000}]}}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/inbounds/test-inbound/clients":
			body := make([]byte, r.ContentLength)
			_, _ = r.Body.Read(body)
			if !strings.Contains(string(body), `"email":"test-user"`) {
				t.Errorf("client request body = %s", body)
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"success":true,"msg":"client created"}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/api/v1/inbounds/test-inbound/clients" && r.URL.Query().Get("email") == "test-user":
			_, _ = w.Write([]byte(`{"success":true,"msg":"client deleted"}`))
		case r.Method == http.MethodPut && r.URL.Path == "/api/v1/inbounds/test-inbound/clients" && r.URL.Query().Get("email") == "test-user":
			body := make([]byte, r.ContentLength)
			_, _ = r.Body.Read(body)
			if !strings.Contains(string(body), `"expiryTime":1800000000`) { t.Errorf("client update body = %s", body) }
			_, _ = w.Write([]byte(`{"success":true,"msg":"client updated"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/stats":
			_, _ = w.Write([]byte(`{"success":true,"obj":{"clients":[{"email":"test-user","up":123,"down":456}],"online":["test-user"]}}`))
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.String())
			http.Error(w, "unexpected route", http.StatusNotFound)
		}
	}))
	defer server.Close()

	host, portText, err := net.SplitHostPort(strings.TrimPrefix(server.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	var port int
	if _, err := fmt.Sscanf(portText, "%d", &port); err != nil {
		t.Fatal(err)
	}
	node := model.Node{
		Address: host, Port: port, Scheme: "http", ApiToken: token,
		AgentMode: true, AllowPrivateAddress: true,
	}

	inbounds, err := NativeAgentListInbounds(context.Background(), node)
	if err != nil {
		t.Fatalf("list inbounds: %v", err)
	}
	if len(inbounds) != 1 || inbounds[0].Tag != "test-inbound" {
		t.Fatalf("unexpected inbound response: %#v", inbounds)
	}
	if err := NativeAgentCreateClient(context.Background(), node, "test-inbound", map[string]any{"email": "test-user", "id": "00000000-0000-4000-8000-000000000001"}); err != nil {
		t.Fatalf("create client: %v", err)
	}
	if err := NativeAgentDeleteClient(context.Background(), node, "test-inbound", "test-user"); err != nil {
		t.Fatalf("delete client: %v", err)
	}
	if err := NativeAgentUpdateClient(context.Background(), node, "test-inbound", "test-user", map[string]any{"email":"test-user","expiryTime":int64(1800000000)}); err != nil {
		t.Fatalf("update client: %v", err)
	}
	hasExpiry, err := NativeAgentClientHasExpiry(context.Background(), node, "test-inbound", "test-user", 1800000000)
	if err != nil || !hasExpiry { t.Fatalf("verify client expiry: matched=%v err=%v", hasExpiry, err) }
	traffic, online, err := NativeAgentQueryStats(context.Background(), node)
	if err != nil { t.Fatalf("query stats: %v", err) }
	if traffic["test-user"].Up != 123 || traffic["test-user"].Down != 456 || !online["test-user"] {
		t.Fatalf("unexpected stats response: traffic=%#v online=%#v", traffic, online)
	}
	if requests != 6 {
		t.Fatalf("received %d requests, want 6", requests)
	}
}

func TestNativeAgentRejectsUnsuccessfulEnvelope(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"success":false,"msg":"invalid node token"}`))
	}))
	defer server.Close()

	host, portText, err := net.SplitHostPort(strings.TrimPrefix(server.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	var port int
	if _, err := fmt.Sscanf(portText, "%d", &port); err != nil {
		t.Fatal(err)
	}
	node := model.Node{
		Address: host, Port: port, Scheme: "http", ApiToken: "test-node-token",
		AgentMode: true, AllowPrivateAddress: true,
	}
	_, err = NativeAgentListInbounds(context.Background(), node)
	if err == nil || !strings.Contains(err.Error(), "invalid node token") {
		t.Fatalf("expected Agent envelope error, got %v", err)
	}
}


func TestProbeNativeAgentLatencyMeasuresHealthOnly(t *testing.T) {
	const token = "test-node-token-with-sufficient-length"
	requests := make(map[string]int)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer "+token {
			t.Errorf("authorization = %q, want bearer token", got)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/health":
			requests["health"]++
			time.Sleep(80 * time.Millisecond)
			_, _ = w.Write([]byte(`{"success":true,"obj":{"version":"0.2.1","uptimeSeconds":900}}`))
		case "/api/v1/capabilities":
			requests["capabilities"]++
			time.Sleep(300 * time.Millisecond)
			_, _ = w.Write([]byte(`{"success":true,"obj":{"xrayManagement":true}}`))
		case "/api/v1/system":
			requests["system"]++
			time.Sleep(300 * time.Millisecond)
			_, _ = w.Write([]byte(`{"success":true,"obj":{"uptimeSeconds":900}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	host, portText, err := net.SplitHostPort(strings.TrimPrefix(server.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	var port int
	if _, err := fmt.Sscanf(portText, "%d", &port); err != nil {
		t.Fatal(err)
	}
	node := model.Node{
		Address: host, Port: port, Scheme: "http", ApiToken: token,
		AgentMode: true, AllowPrivateAddress: true,
	}

	started := time.Now()
	patch := probeNativeAgentNode(node)
	total := time.Since(started)
	if patch["status"] != "online" {
		t.Fatalf("expected online status, got %v (error: %v)", patch["status"], patch["last_error"])
	}
	if patch["agent_version"] != "0.2.1" {
		t.Fatalf("agent version was not decoded from response envelope: %v", patch["agent_version"])
	}
	if patch["xray_state"] != "managed" {
		t.Fatalf("Xray management capability was not decoded from response envelope: %v", patch["xray_state"])
	}
	if patch["uptime_secs"] != uint64(900) {
		t.Fatalf("system uptime was not decoded from response envelope: %v", patch["uptime_secs"])
	}
	latency := patch["latency_ms"].(int)
	if latency < 50 || latency >= 250 {
		t.Fatalf("health latency = %dms, want the health-only round trip (50-249ms)", latency)
	}
	if total < 600*time.Millisecond {
		t.Fatalf("test server delays were not included in total probe duration: %s", total)
	}
	if requests["health"] != 1 || requests["capabilities"] != 1 || requests["system"] != 1 {
		t.Fatalf("unexpected probe requests: %#v", requests)
	}
}

func TestNativeAgentInboundHasClientReadsLiveXraySettings(t *testing.T) {
 const token = "test-node-token-with-sufficient-length"
 server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
  if r.Method != http.MethodGet || r.URL.Path != "/api/v1/inbounds" {
   http.Error(w, "unexpected route", http.StatusNotFound)
   return
  }
  if got := r.Header.Get("Authorization"); got != "Bearer "+token {
   http.Error(w, "unauthorized", http.StatusUnauthorized)
   return
  }
  _, _ = w.Write([]byte(`{"success":true,"obj":[{"tag":"test-inbound","port":10085,"protocol":"vless","settings":{"clients":[{"email":"amin-user-01","id":"00000000-0000-4000-8000-000000000001"}]}}]}`))
 }))
 defer server.Close()

 host, portText, err := net.SplitHostPort(strings.TrimPrefix(server.URL, "http://"))
 if err != nil { t.Fatal(err) }
 var port int
 if _, err := fmt.Sscanf(portText, "%d", &port); err != nil { t.Fatal(err) }
 node := model.Node{Address:host,Port:port,Scheme:"http",ApiToken:token,AgentMode:true,AllowPrivateAddress:true}

 found, err := NativeAgentInboundHasClient(context.Background(), node, "test-inbound", "AMIN-USER-01")
 if err != nil { t.Fatalf("verify existing client: %v", err) }
 if !found { t.Fatal("expected client to be found in live Xray settings") }

 found, err = NativeAgentInboundHasClient(context.Background(), node, "test-inbound", "missing-user")
 if err != nil { t.Fatalf("verify missing client: %v", err) }
 if found { t.Fatal("unexpectedly found missing client") }

 if _, err = NativeAgentInboundHasClient(context.Background(), node, "missing-inbound", "amin-user-01"); err == nil {
  t.Fatal("expected missing inbound to be reported")
 }
}


func TestPreserveNodeClientSnapshotKeepsTrafficAndLastOnline(t *testing.T) {
 previous := map[string]model.NodeClientSnapshot{
  "amin-user": {
   Email: "AMIN-USER", Up: 1234, Down: 5678, Total: 6912,
   Online: true, LastOnline: 1700000000,
  },
 }
 current := []model.NodeClientSnapshot{
  {Email: "amin-user", Enable: true, ExpiryTime: 1800000000, LastSyncAt: 1800000001},
  {Email: "new-user", Enable: true, LastSyncAt: 1800000001},
 }
 got := preserveNodeClientSnapshot(previous, current)
 if got[0].Up != 1234 || got[0].Down != 5678 || got[0].Total != 6912 {
  t.Fatalf("existing traffic counters were reset: %#v", got[0])
 }
 if got[0].Online || got[0].LastOnline != 1700000000 {
  t.Fatalf("stale online state was retained or last-online timestamp was reset: %#v", got[0])
 }
 if got[0].ExpiryTime != 1800000000 || got[0].LastSyncAt != 1800000001 {
  t.Fatalf("fresh configuration metadata was not retained: %#v", got[0])
 }
 if got[1].Up != 0 || got[1].Online || got[1].LastOnline != 0 {
  t.Fatalf("new client unexpectedly inherited old snapshot data: %#v", got[1])
 }
}


func TestProbeNodeAutoDetectsAminAgentBehindLegacyPanelMode(t *testing.T) {
 const token = "test-node-token-with-sufficient-length"
 server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
  if got := r.Header.Get("Authorization"); got != "Bearer "+token {
   http.Error(w, "unauthorized", http.StatusUnauthorized)
   return
  }
  switch r.URL.Path {
  case "/panel/api/server/status":
   http.NotFound(w, r)
  case "/health":
   _, _ = w.Write([]byte(`{"success":true,"obj":{"version":"0.2.1","uptimeSeconds":900}}`))
  case "/api/v1/capabilities":
   _, _ = w.Write([]byte(`{"success":true,"obj":{"xrayManagement":true}}`))
  case "/api/v1/system":
   _, _ = w.Write([]byte(`{"success":true,"obj":{"uptimeSeconds":900}}`))
  default:
   http.NotFound(w, r)
  }
 }))
 defer server.Close()

 host, portText, err := net.SplitHostPort(strings.TrimPrefix(server.URL, "http://"))
 if err != nil { t.Fatal(err) }
 var port int
 if _, err := fmt.Sscanf(portText, "%d", &port); err != nil { t.Fatal(err) }
 // This reproduces the stale database row: the SSH tunnel forwards to the
 // Agent, but the row is still marked as a regular Sanaei panel.
 node := model.Node{
  Address: host, Port: port, Scheme: "http", ApiToken: token,
  AgentMode: false, AllowPrivateAddress: true,
 }
 patch := probeNode(node)
 if patch["status"] != "online" {
  t.Fatalf("expected Agent tunnel to be detected as online, got status=%v error=%v", patch["status"], patch["last_error"])
 }
 if patch["agent_mode"] != true {
  t.Fatalf("expected probe to persist Agent mode, got %#v", patch["agent_mode"])
 }
 if patch["agent_version"] != "0.2.1" {
  t.Fatalf("expected detected Agent version 0.2.1, got %v", patch["agent_version"])
 }
}
