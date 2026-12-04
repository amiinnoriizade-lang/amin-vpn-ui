package job

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/mhsanaei/3x-ui/v2/database/model"
)

// SSHNodeListInbounds reads the active Xray JSON config discovered from the
// remote systemd service. The discovered path is sent as JSON stdin, never
// interpolated into a shell command.
func SSHNodeListInbounds(ctx context.Context, n model.Node) ([]NativeAgentInbound, error) {
	if !n.SSHMode {
		return nil, fmt.Errorf("node is not configured for direct SSH")
	}
	paths, err := SSHNodeDiscoverXrayPaths(ctx, n)
	if err != nil {
		return nil, err
	}
	cfg, err := SSHNodeConfigFromModel(n)
	if err != nil {
		return nil, err
	}
	payload, err := json.Marshal(map[string]string{"configPath": paths.ConfigPath})
	if err != nil {
		return nil, err
	}
	const script = `import json, sys
try:
    req=json.load(sys.stdin)
    with open(req["configPath"],"r",encoding="utf-8") as f:
        config=json.load(f)
    print(json.dumps({"inbounds":config.get("inbounds",[])},ensure_ascii=False))
except Exception as e:
    print(str(e),file=sys.stderr)
    sys.exit(1)
`
	command := "python3 -c '" + strings.ReplaceAll(script, "'", "'\\''") + "'"
	raw, err := RunSSHNodeCommandInput(cfg, command, payload)
	if err != nil {
		return nil, fmt.Errorf("read active Xray config over SSH: %w", err)
	}
	var config struct {
		Inbounds []struct {
			Tag string `json:"tag"`
			Port int `json:"port"`
			Listen string `json:"listen"`
			Protocol string `json:"protocol"`
			Settings json.RawMessage `json:"settings"`
			StreamSettings json.RawMessage `json:"streamSettings"`
		} `json:"inbounds"`
	}
	if err = json.Unmarshal(raw, &config); err != nil {
		return nil, fmt.Errorf("decode Xray inbounds: %w", err)
	}
	result := make([]NativeAgentInbound, 0, len(config.Inbounds))
	for _, ib := range config.Inbounds {
		tag := strings.TrimSpace(ib.Tag)
		if tag == "" || ib.Port < 1 || ib.Port > 65535 {
			continue
		}
		result = append(result, NativeAgentInbound{
			Tag: tag, Port: ib.Port, Listen: ib.Listen,
			Protocol: strings.ToLower(strings.TrimSpace(ib.Protocol)),
			Settings: ib.Settings, StreamSettings: ib.StreamSettings,
		})
	}
	return result, nil
}
