package job

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/mhsanaei/3x-ui/v2/database/model"
	"github.com/mhsanaei/3x-ui/v2/util/nodetoken"
)

func SSHNodeConfigFromModel(n model.Node) (SSHNodeConfig,error) {
	key,err:=nodetoken.Decrypt(n.SSHPrivateKey)
	if err!=nil { return SSHNodeConfig{},fmt.Errorf("decrypt SSH private key: %w",err) }
	port:=n.SSHPort
	if port==0 { port=22 }
	return SSHNodeConfig{Address:n.Address,Port:port,Username:n.SSHUsername,PrivateKey:[]byte(key),Timeout:15*time.Second},nil
}

// SSHNodePersistVLESSClient updates config.json atomically and validates the
// candidate with xray -test before replacing the active file. The remote Python
// program is constant; all user data is delivered as JSON on stdin.
func SSHNodePersistVLESSClient(ctx context.Context,n model.Node,tag,email,id,flow string,add bool) error {
 return SSHNodePersistVLESSClientWithExpiry(ctx,n,tag,email,id,flow,0,add)
}

// SSHNodePersistVLESSClientWithExpiry stores expiry metadata alongside the
// VLESS client. Xray ignores this panel-owned field; the panel's SSH sync job
// enforces it by removing the client from both live Xray and config.json.
func SSHNodePersistVLESSClientWithExpiry(ctx context.Context,n model.Node,tag,email,id,flow string,expiryTime int64,add bool) error {
	if !n.SSHMode { return fmt.Errorf("node is not configured for direct SSH") }
	tag,email,id=strings.TrimSpace(tag),strings.TrimSpace(email),strings.TrimSpace(id)
	if tag=="" || email=="" || (add && id=="") { return fmt.Errorf("inbound tag and email are required; UUID is required when adding") }
	paths,err:=SSHNodeDiscoverXrayPaths(ctx,n)
	if err!=nil { return err }
	payload,err:=json.Marshal(map[string]any{"tag":tag,"email":email,"id":id,"flow":flow,"expiryTime":expiryTime,"add":add,"configPath":paths.ConfigPath,"binaryPath":paths.BinaryPath})
	if err!=nil { return err }
	cfg,err:=SSHNodeConfigFromModel(n)
	if err!=nil { return err }
	const script = `import json, os, sys, tempfile, shutil, subprocess, time
try:
    req=json.load(sys.stdin)
    p=req["configPath"]
    xray=req["binaryPath"]
    with open(p, "r", encoding="utf-8") as f: config=json.load(f)
    matches=[i for i in config.get("inbounds",[]) if i.get("tag")==req["tag"]]
    if len(matches)!=1: raise RuntimeError("inbound tag was not found uniquely")
    inbound=matches[0]
    if str(inbound.get("protocol","")).lower()!="vless": raise RuntimeError("only VLESS inbounds are currently supported for persistent SSH management")
    settings=inbound.get("settings") or {}
    clients=settings.setdefault("clients",[])
    email=req["email"]
    if req["add"]:
        if any(str(c.get("email","")).lower()==email.lower() for c in clients): raise RuntimeError("client email already exists in inbound")
        item={"id":req["id"],"email":email}
        if req.get("flow"): item["flow"]=req["flow"]
        if req.get("expiryTime",0)>0: item["expiryTime"]=req["expiryTime"]
        clients.append(item)
    else:
        before=len(clients)
        settings["clients"]=[c for c in clients if str(c.get("email","")).lower()!=email.lower()]
        if len(settings["clients"])==before: raise RuntimeError("client email not found in inbound")
    directory=os.path.dirname(p)
    fd,tmp=tempfile.mkstemp(prefix=".amin-xray-",suffix=".json",dir=directory)
    os.close(fd)
    try:
        with open(tmp,"w",encoding="utf-8") as f:
            json.dump(config,f,ensure_ascii=False,indent=2)
            f.write("\n")
        shutil.copystat(p,tmp)
        check=subprocess.run([xray,"run","-test","-config",tmp],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,timeout=20)
        if check.returncode!=0: raise RuntimeError("Xray config validation failed: "+check.stdout[-1500:])
        backup=p+".bak-aminui-"+time.strftime("%Y%m%d-%H%M%S")
        shutil.copy2(p,backup)
        os.replace(tmp,p)
    finally:
        if os.path.exists(tmp): os.unlink(tmp)
    print("OK")
except Exception as e:
    print(str(e),file=sys.stderr)
    sys.exit(1)
`
	command:="python3 -c '"+strings.ReplaceAll(script,"'","'\\''")+"'"
	_,err=RunSSHNodeCommandInput(cfg,command,payload)
	if err!=nil { return fmt.Errorf("persist VLESS client in Xray config: %w",err) }
	return nil
}

// SSHNodeSetVLESSClientExpiry changes only the panel-owned expiryTime field.
// It preserves the complete client object and validates the candidate Xray
// configuration before atomically replacing the file.
func SSHNodeSetVLESSClientExpiry(ctx context.Context, n model.Node, tag, email string, expiryTime int64) error {
	if !n.SSHMode { return fmt.Errorf("node is not configured for direct SSH") }
	tag, email = strings.TrimSpace(tag), strings.TrimSpace(email)
	if tag == "" || email == "" || expiryTime < 0 { return fmt.Errorf("inbound tag, email and a non-negative expiry are required") }
	paths, err := SSHNodeDiscoverXrayPaths(ctx,n)
	if err != nil { return err }
	payload, err := json.Marshal(map[string]any{"tag":tag,"email":email,"expiryTime":expiryTime,"configPath":paths.ConfigPath,"binaryPath":paths.BinaryPath})
	if err != nil { return err }
	cfg, err := SSHNodeConfigFromModel(n)
	if err != nil { return err }
	const script = `import json, os, sys, tempfile, shutil, subprocess, time
try:
    req=json.load(sys.stdin)
    p=req["configPath"]
    xray=req["binaryPath"]
    with open(p,"r",encoding="utf-8") as f: config=json.load(f)
    matches=[i for i in config.get("inbounds",[]) if i.get("tag")==req["tag"]]
    if len(matches)!=1: raise RuntimeError("inbound tag was not found uniquely")
    inbound=matches[0]
    if str(inbound.get("protocol","")).lower()!="vless": raise RuntimeError("only VLESS clients are supported")
    clients=(inbound.get("settings") or {}).get("clients") or []
    found=[c for c in clients if str(c.get("email","")).lower()==req["email"].lower()]
    if len(found)!=1: raise RuntimeError("client email was not found uniquely in inbound")
    if req["expiryTime"]>0: found[0]["expiryTime"]=req["expiryTime"]
    else: found[0].pop("expiryTime",None)
    directory=os.path.dirname(p)
    fd,tmp=tempfile.mkstemp(prefix=".amin-xray-",suffix=".json",dir=directory)
    os.close(fd)
    try:
        with open(tmp,"w",encoding="utf-8") as f:
            json.dump(config,f,ensure_ascii=False,indent=2); f.write("\\n")
        shutil.copystat(p,tmp)
        check=subprocess.run([xray,"run","-test","-config",tmp],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,timeout=20)
        if check.returncode!=0: raise RuntimeError("Xray config validation failed: "+check.stdout[-1500:])
        backup=p+".bak-aminui-"+time.strftime("%Y%m%d-%H%M%S")
        shutil.copy2(p,backup)
        os.replace(tmp,p)
    finally:
        if os.path.exists(tmp): os.unlink(tmp)
    print("OK")
except Exception as e:
    print(str(e),file=sys.stderr); sys.exit(1)
`
	command := "python3 -c '"+strings.ReplaceAll(script,"'","'\\''")+"'"
	if _, err = RunSSHNodeCommandInput(cfg, command, payload); err != nil { return fmt.Errorf("update VLESS expiry in Xray config: %w", err) }
	return nil
}
