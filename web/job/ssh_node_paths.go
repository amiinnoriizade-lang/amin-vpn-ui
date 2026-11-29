package job

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/mhsanaei/3x-ui/v2/database/model"
)

// SSHNodeXrayPaths identifies the executable and JSON file used by the active
// systemd-managed Xray service. Paths are discovered remotely, never supplied
// by the panel user or interpolated into a shell command.
type SSHNodeXrayPaths struct {
	ConfigPath string `json:"configPath"`
	BinaryPath string `json:"binaryPath"`
}

func SSHNodeDiscoverXrayPaths(ctx context.Context, n model.Node) (SSHNodeXrayPaths, error) {
	if !n.SSHMode {
		return SSHNodeXrayPaths{}, fmt.Errorf("node is not configured for direct SSH")
	}
	cfg, err := SSHNodeConfigFromModel(n)
	if err != nil {
		return SSHNodeXrayPaths{}, err
	}
	cfg.Timeout = 15 * time.Second
	const script = `import json, os, re, shlex, shutil, subprocess, sys
try:
    raw=""
    for unit in ("xray.service","xray"):
        result=subprocess.run(["systemctl","show",unit,"--property=ExecStart","--value"],stdout=subprocess.PIPE,stderr=subprocess.DEVNULL,text=True,timeout=5)
        if result.returncode==0 and result.stdout.strip():
            raw=result.stdout.strip()
            break
    argv=[]
    match=re.search(r"argv\\[\\]=(.*?)(?:\\s*;\\s*|})",raw)
    if match:
        argv=shlex.split(match.group(1))
    path_match=re.search(r"(?:^|[;{]\\s*)path=([^ ;]+)",raw)
    binary=path_match.group(1) if path_match else (argv[0] if argv else "")
    if binary and not os.path.isabs(binary):
        binary=shutil.which(binary) or ""
    if not binary:
        for candidate in ("/usr/local/bin/xray","/usr/bin/xray","/usr/local/bin/xray-linux-amd64"):
            if os.path.isfile(candidate) and os.access(candidate,os.X_OK):
                binary=candidate
                break
    config=""
    for i,arg in enumerate(argv):
        if arg in ("-c","-config","--config") and i+1<len(argv):
            config=argv[i+1]
            break
        for prefix in ("-c=","-config=","--config="):
            if arg.startswith(prefix):
                config=arg[len(prefix):]
                break
        if config:
            break
        if arg in ("-confdir","--confdir"):
            raise RuntimeError("Xray is configured with a config directory; SSH management currently requires one JSON config file")
    if not config:
        for candidate in ("/usr/local/etc/xray/config.json","/etc/xray/config.json","/usr/share/xray/config.json"):
            if os.path.isfile(candidate):
                config=candidate
                break
    if not binary or not os.path.isfile(binary) or not os.access(binary,os.X_OK):
        raise RuntimeError("could not identify the active Xray executable from xray.service")
    if not config or not os.path.isabs(config) or not os.path.isfile(config):
        raise RuntimeError("could not identify the active Xray JSON config file from xray.service")
    print(json.dumps({"configPath":config,"binaryPath":binary}))
except Exception as e:
    print(str(e),file=sys.stderr)
    sys.exit(1)
`
	out, err := RunSSHNodeCommand(cfg, "python3 -c '"+strings.ReplaceAll(script, "'", "'\\''")+"'")
	if err != nil {
		return SSHNodeXrayPaths{}, fmt.Errorf("discover active Xray paths over SSH: %w", err)
	}
	var paths SSHNodeXrayPaths
	if err := json.Unmarshal(out, &paths); err != nil {
		return SSHNodeXrayPaths{}, fmt.Errorf("decode discovered Xray paths: %w", err)
	}
	if paths.ConfigPath == "" || paths.BinaryPath == "" {
		return SSHNodeXrayPaths{}, fmt.Errorf("remote Xray path discovery returned incomplete paths")
	}
	return paths, nil
}
