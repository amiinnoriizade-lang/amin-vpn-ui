package job

import (
	"testing"

	statscommand "github.com/xtls/xray-core/app/stats/command"
)

func TestParseSSHXrayStats(t *testing.T) {
	got := parseSSHXrayStats([]*statscommand.Stat{
		{Name: "user>>>Alice>>>traffic>>>uplink", Value: 1200},
		{Name: "user>>>alice>>>traffic>>>downlink", Value: 3400},
		{Name: "user>>>alice>>>traffic>>>uplink", Value: 1100},
		{Name: "user>>>bob>>>traffic>>>uplink", Value: 77},
		{Name: "inbound>>>test>>>traffic>>>uplink", Value: 999},
		{Name: "user>>>alice>>>traffic>>>unknown", Value: 999},
		nil,
	})
	if len(got) != 2 {
		t.Fatalf("expected two users, got %#v", got)
	}
	if got["alice"].Up != 1200 || got["alice"].Down != 3400 {
		t.Fatalf("alice counters = %#v, want up=1200 down=3400", got["alice"])
	}
	if got["bob"].Up != 77 || got["bob"].Down != 0 {
		t.Fatalf("bob counters = %#v, want up=77 down=0", got["bob"])
	}
}
