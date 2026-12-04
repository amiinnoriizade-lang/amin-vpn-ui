package job

import (
 "context"
 "encoding/json"
 "fmt"
 "hash/fnv"
 "net/http"
 "net/url"
 "strings"
 "time"

 "github.com/mhsanaei/3x-ui/v2/database"
 "github.com/mhsanaei/3x-ui/v2/database/model"
 "gorm.io/gorm"
)

// NativeAgentInbound is the read-only Xray inbound shape returned by AMIN Node Agent.
type NativeAgentInbound struct {
 Tag string `json:"tag"`
 Port int `json:"port"`
 Listen string `json:"listen"`
 Protocol string `json:"protocol"`
 Settings json.RawMessage `json:"settings"`
 StreamSettings json.RawMessage `json:"streamSettings"`
}

type nativeAgentClient struct {
 Email string `json:"email"`
 Enable *bool `json:"enable"`
 ExpiryTime int64 `json:"expiryTime"`
}

type nativeAgentSettings struct {
 Clients []nativeAgentClient `json:"clients"`
}

// decodeNativeAgentObject accepts both the Agent's standard {success,obj} envelope
// and direct JSON payloads used by older Agent builds.
func decodeNativeAgentObject(raw []byte, target any) error {
	var envelope struct {
		Success *bool           `json:"success"`
		Obj     json.RawMessage `json:"obj"`
		Msg     string          `json:"msg"`
		Error   string          `json:"error"`
	}
	if len(raw) > 0 && raw[0] == '{' {
		if err := json.Unmarshal(raw, &envelope); err != nil {
			return fmt.Errorf("decode AMIN Agent response: %w", err)
		}
		if envelope.Success != nil {
			if !*envelope.Success {
				message := strings.TrimSpace(envelope.Msg)
				if message == "" { message = strings.TrimSpace(envelope.Error) }
				if message == "" { message = "Agent returned success=false" }
				return fmt.Errorf("AMIN Agent API: %s", message)
			}
			if len(envelope.Obj) == 0 || string(envelope.Obj) == "null" {
				return fmt.Errorf("AMIN Agent response has no obj payload")
			}
			raw = envelope.Obj
		}
	}
	if err := json.Unmarshal(raw, target); err != nil {
		return fmt.Errorf("decode AMIN Agent payload: %w", err)
	}
	return nil
}

func NativeAgentListInbounds(ctx context.Context, n model.Node) ([]NativeAgentInbound, error) {
 raw, err := nodeRequestBody(ctx, n, http.MethodGet, "api/v1/inbounds", nil)
 if err != nil {
  return nil, err
 }

 var inbounds []NativeAgentInbound
 if err := decodeNativeAgentObject(raw, &inbounds); err != nil {
  return nil, fmt.Errorf("decode AMIN Agent inbound list: %w", err)
 }
 if inbounds == nil {
  inbounds = []NativeAgentInbound{}
 }
 return inbounds, nil
}

// NativeAgentCreateInbound creates a new Xray listener through the authenticated Agent API.
// The caller must validate port conflicts and verify the resulting live inbound.
func NativeAgentCreateInbound(ctx context.Context, n model.Node, inbound map[string]any) error {
 tag, _ := inbound["tag"].(string)
 if strings.TrimSpace(tag) == "" {
  return fmt.Errorf("native inbound tag is required")
 }
 port, ok := inbound["port"].(int)
 if !ok || port < 1 || port > 65535 {
  return fmt.Errorf("native inbound port must be between 1 and 65535")
 }
 body, err := json.Marshal(inbound)
 if err != nil {
  return fmt.Errorf("encode native inbound: %w", err)
 }
 _, err = nodeRequestBody(ctx, n, http.MethodPost, "api/v1/inbounds", body)
 if err != nil {
  return fmt.Errorf("AMIN Agent could not create inbound on port %d: %w", port, err)
 }
 return nil
}

func NativeAgentCreateClient(ctx context.Context, n model.Node, tag string, client map[string]any) error {
 if strings.TrimSpace(tag)=="" { return fmt.Errorf("native inbound tag is missing") }
 body, err := json.Marshal(client)
 if err != nil { return err }
 endpoint := "api/v1/inbounds/" + url.PathEscape(tag) + "/clients"
 _, err = nodeRequestBody(ctx, n, http.MethodPost, endpoint, body)
 return err
}

 // NativeAgentUpdateClient updates metadata and protocol-specific client fields
 // without replacing omitted credentials. Xray itself does not enforce expiryTime;
 // the panel's node sync job enforces this metadata for supported client protocols.
func NativeAgentUpdateClient(ctx context.Context, n model.Node, tag, email string, updates map[string]any) error {
 tag = strings.TrimSpace(tag)
 email = strings.TrimSpace(email)
 if tag == "" || email == "" { return fmt.Errorf("inbound tag and client email are required") }
 body, err := json.Marshal(updates)
 if err != nil { return fmt.Errorf("encode native client update: %w", err) }
 endpoint := "api/v1/inbounds/" + url.PathEscape(tag) + "/clients?email=" + url.QueryEscape(email)
 _, err = nodeRequestBody(ctx, n, http.MethodPut, endpoint, body)
 if err != nil { return fmt.Errorf("AMIN Agent could not update client %s: %w", email, err) }
 return nil
}

type nativeAgentTraffic struct { Email string `json:"email"`; Up int64 `json:"up"`; Down int64 `json:"down"` }
type nativeAgentStats struct { Clients []nativeAgentTraffic `json:"clients"`; Online []string `json:"online"` }

func NativeAgentQueryStats(ctx context.Context, n model.Node) (map[string]nativeAgentTraffic, map[string]bool, error) {
 raw, err := nodeRequestBody(ctx,n,http.MethodGet,"api/v1/stats",nil)
 if err != nil { return nil,nil,err }
 var stats nativeAgentStats
 if err:=decodeNativeAgentObject(raw,&stats);err!=nil { return nil,nil,fmt.Errorf("decode AMIN Agent stats: %w",err) }
 traffic:=make(map[string]nativeAgentTraffic,len(stats.Clients))
 for _,client:=range stats.Clients { email:=strings.ToLower(strings.TrimSpace(client.Email)); if email!="" { client.Email=email; traffic[email]=client } }
 online:=make(map[string]bool,len(stats.Online))
 for _,email:=range stats.Online { email=strings.ToLower(strings.TrimSpace(email)); if email!="" { online[email]=true } }
 return traffic,online,nil
}

// NativeAgentInboundHasClient confirms that a client is present in the live Xray
// configuration, rather than trusting only the mutation endpoint's HTTP response.
func NativeAgentInboundHasClient(ctx context.Context, n model.Node, tag, email string) (bool, error) {
 tag = strings.TrimSpace(tag)
 email = strings.ToLower(strings.TrimSpace(email))
 if tag == "" || email == "" {
  return false, fmt.Errorf("inbound tag and client email are required")
 }
 inbounds, err := NativeAgentListInbounds(ctx, n)
 if err != nil {
  return false, fmt.Errorf("verify AMIN Agent client: %w", err)
 }
 for _, inbound := range inbounds {
  if inbound.Tag != tag {
   continue
  }
  var settings nativeAgentSettings
  if len(inbound.Settings) > 0 {
   if err := json.Unmarshal(inbound.Settings, &settings); err != nil {
    return false, fmt.Errorf("decode clients for inbound %s: %w", tag, err)
   }
  }
  for _, client := range settings.Clients {
   if strings.EqualFold(strings.TrimSpace(client.Email), email) {
    return true, nil
   }
  }
  return false, nil
 }
 return false, fmt.Errorf("inbound %q is no longer present on AMIN Agent", tag)
}

func NativeAgentClientHasExpiry(ctx context.Context, n model.Node, tag, email string, expiryTime int64) (bool, error) {
 inbounds,err:=NativeAgentListInbounds(ctx,n)
 if err!=nil { return false,fmt.Errorf("verify AMIN Agent client expiry: %w",err) }
 for _,inbound:=range inbounds {
  if inbound.Tag!=tag { continue }
  var settings nativeAgentSettings
  if len(inbound.Settings)>0 {
   if err:=json.Unmarshal(inbound.Settings,&settings);err!=nil { return false,fmt.Errorf("decode clients for inbound %s: %w",tag,err) }
  }
  for _,client:=range settings.Clients {
   if strings.EqualFold(strings.TrimSpace(client.Email),strings.TrimSpace(email)) { return client.ExpiryTime==expiryTime,nil }
  }
  return false,nil
 }
 return false,fmt.Errorf("inbound %q is no longer present on AMIN Agent",tag)
}

func NativeAgentDeleteClient(ctx context.Context, n model.Node, tag, email string) error {
 if strings.TrimSpace(tag)=="" || strings.TrimSpace(email)=="" { return fmt.Errorf("inbound tag and client email are required") }
 endpoint := "api/v1/inbounds/" + url.PathEscape(tag) + "/clients?email=" + url.QueryEscape(email)
 _, err := nodeRequestBody(ctx, n, http.MethodDelete, endpoint, nil)
 return err
}

func NativeAgentInboundID(tag string) int {
 h:=fnv.New32a()
 _,_ = h.Write([]byte(tag))
 id:=int(h.Sum32() & 0x7fffffff)
 if id==0 { return 1 }
 return id
}

func nativeInboundID(tag string) int { return NativeAgentInboundID(tag) }

func nativeClientEnabled(enabled *bool) bool {
	// Xray client objects commonly omit the enable field; omission means enabled.
	return enabled == nil || *enabled
}

func syncNativeAgentNode(n model.Node, now int64, previousCounters map[string]nodeCounterSample) (map[string]nodeCounterSample, []nodeClientDelta, []string, map[string]int64, error) {
 ctx,cancel:=context.WithTimeout(context.Background(),12*time.Second)
 defer cancel()
 inbounds,err:=NativeAgentListInbounds(ctx,n)
 if err!=nil { return nil,nil,nil,nil,fmt.Errorf("fetch AMIN Agent inbounds: %w",err) }
 // Xray ignores the panel-owned expiryTime field. Enforce it here by deleting
 // expired clients through the authenticated Agent API, then re-read live config.
 expiredRemoved := false
 for _, inbound := range inbounds {
  var settings nativeAgentSettings
  if len(inbound.Settings)>0 {
   if decodeErr:=json.Unmarshal(inbound.Settings,&settings);decodeErr!=nil {
    return nil,nil,nil,nil,fmt.Errorf("decode clients for expiry in inbound %s: %w",inbound.Tag,decodeErr)
   }
  }
  for _, client := range settings.Clients {
   email:=strings.TrimSpace(client.Email)
   if email=="" || client.ExpiryTime<=0 || client.ExpiryTime>now { continue }
   if deleteErr:=NativeAgentDeleteClient(ctx,n,inbound.Tag,email);deleteErr!=nil {
    return nil,nil,nil,nil,fmt.Errorf("expire native client %s on inbound %s: %w",email,inbound.Tag,deleteErr)
   }
   expiredRemoved=true
  }
 }
 if expiredRemoved {
  inbounds,err=NativeAgentListInbounds(ctx,n)
  if err!=nil { return nil,nil,nil,nil,fmt.Errorf("re-read AMIN Agent inbounds after expiry cleanup: %w",err) }
 }
 statsByEmail:=make(map[string]nativeAgentTraffic)
 onlineByEmail:=make(map[string]bool)
 statsAvailable:=false
 if traffic,online,statsErr:=NativeAgentQueryStats(ctx,n);statsErr==nil { statsByEmail,onlineByEmail,statsAvailable=traffic,online,true }
 rows:=make([]model.NodeInboundSnapshot,0,len(inbounds))
 clients:=make(map[string]*model.NodeClientSnapshot)
 ids:=make(map[int]string,len(inbounds))
 for _,ib:=range inbounds {
  tag:=strings.TrimSpace(ib.Tag)
  if tag=="" { return nil,nil,nil,nil,fmt.Errorf("AMIN Agent returned an inbound without a tag") }
  remoteID:=nativeInboundID(tag)
  if old,exists:=ids[remoteID]; exists && old!=tag { return nil,nil,nil,nil,fmt.Errorf("inbound tag hash collision between %q and %q",old,tag) }
  ids[remoteID]=tag
  var settings nativeAgentSettings
  if len(ib.Settings)>0 { if err:=json.Unmarshal(ib.Settings,&settings); err!=nil { return nil,nil,nil,nil,fmt.Errorf("decode clients for inbound %s: %w",tag,err) } }
  rows=append(rows,model.NodeInboundSnapshot{
   NodeID:n.Id,RemoteID:remoteID,Tag:tag,RemoteTag:tag,Remark:tag,Protocol:strings.ToLower(ib.Protocol),
   Listen:ib.Listen,Port:ib.Port,Enable:true,ClientCount:len(settings.Clients),LastSyncAt:now,
  })
  for _,client:=range settings.Clients {
   email:=strings.ToLower(strings.TrimSpace(client.Email))
   if email=="" { continue }
   enabled:=nativeClientEnabled(client.Enable)
   item:=clients[email]
   if item==nil {
    item=&model.NodeClientSnapshot{NodeID:n.Id,Email:email,Enable:enabled,LastSyncAt:now}
    clients[email]=item
   } else {
    // A username may be present on several inbounds; it is enabled if any
    // corresponding Xray client is enabled. Missing enable fields default to true.
    item.Enable=item.Enable || enabled
   }
   if client.ExpiryTime>item.ExpiryTime { item.ExpiryTime=client.ExpiryTime }
  }
 }
 clientRows:=make([]model.NodeClientSnapshot,0,len(clients))
 for _,client:=range clients { clientRows=append(clientRows,*client) }
 db:=database.GetDB()
 err=db.Transaction(func(tx *gorm.DB) error {
  // Preserve last-known counters when the optional Xray StatsService is unavailable.
  // Online is deliberately reset to false in that case to avoid stale live indicators.
  var previous []model.NodeClientSnapshot
  if e:=tx.Where("node_id = ?",n.Id).Find(&previous).Error;e!=nil{return e}
  previousByEmail:=make(map[string]model.NodeClientSnapshot,len(previous))
  for _,old:=range previous { previousByEmail[strings.ToLower(strings.TrimSpace(old.Email))]=old }
  clientRows=preserveNodeClientSnapshot(previousByEmail,clientRows)
  for i:=range clientRows {
   email:=strings.ToLower(strings.TrimSpace(clientRows[i].Email))
   if statsAvailable {
    if traffic,ok:=statsByEmail[email];ok { clientRows[i].Up=traffic.Up; clientRows[i].Down=traffic.Down; clientRows[i].Total=traffic.Up+traffic.Down }
    clientRows[i].Online=onlineByEmail[email]
    if clientRows[i].Online { clientRows[i].LastOnline=now }
   } else { clientRows[i].Online=false }
  }
  if e:=tx.Where("node_id = ?",n.Id).Delete(&model.NodeInboundSnapshot{}).Error;e!=nil{return e}
  if e:=tx.Where("node_id = ?",n.Id).Delete(&model.NodeClientSnapshot{}).Error;e!=nil{return e}
  if len(rows)>0 { if e:=tx.CreateInBatches(&rows,100).Error;e!=nil{return e} }
  if len(clientRows)>0 { if e:=tx.CreateInBatches(&clientRows,200).Error;e!=nil{return e} }
  return tx.Model(&model.Node{}).Where("id = ?",n.Id).Updates(map[string]any{
   "inbound_count":len(rows),"client_count":len(clientRows),"last_sync_at":now,"last_sync_error":"",
  }).Error
 })
 if err!=nil { return nil,nil,nil,nil,err }
 aggregates:=make(map[string]*nodeClientAggregate,len(clientRows))
 for _,client:=range clientRows { aggregates[client.Email]=&nodeClientAggregate{Up:client.Up,Down:client.Down,Total:client.Total,ExpiryTime:client.ExpiryTime,Enable:client.Enable,Online:client.Online,LastOnline:client.LastOnline} }
 next,deltas:=nodeSpeedDelta(previousCounters,aggregates,now)
 onlineEmails:=make([]string,0,len(onlineByEmail))
 lastOnline:=make(map[string]int64,len(clientRows))
 for _,client:=range clientRows { if client.Online { onlineEmails=append(onlineEmails,client.Email) }; if client.LastOnline>0 { lastOnline[client.Email]=client.LastOnline } }
 return next,deltas,onlineEmails,lastOnline,nil
}


func preserveNodeClientSnapshot(previous map[string]model.NodeClientSnapshot, current []model.NodeClientSnapshot) []model.NodeClientSnapshot {
 for i := range current {
  key := strings.ToLower(strings.TrimSpace(current[i].Email))
  if old, ok := previous[key]; ok {
   current[i].Up = old.Up
   current[i].Down = old.Down
   current[i].Total = old.Total
   current[i].LastOnline = old.LastOnline
  }
 }
 return current
}

func probeNativeAgentNode(n model.Node) map[string]any {
 patch:=map[string]any{
  "last_heartbeat":time.Now().Unix(),"status":"offline","latency_ms":0,"last_error":"",
  "cpu_pct":0,"mem_pct":0,"uptime_secs":uint64(0),"panel_version":"",
  "agent_version":"","xray_version":"","xray_state":"","net_up":uint64(0),"net_down":uint64(0),
 }
 fail:=func(err error) map[string]any { patch["last_error"]=err.Error(); return patch }
 ctx,cancel:=context.WithTimeout(context.Background(),nodeHeartbeatTimeout)
 defer cancel()
 healthStarted:=time.Now()
 health,err:=nodeRequestBody(ctx,n,http.MethodGet,"health",nil)
 if err!=nil { return fail(fmt.Errorf("AMIN Agent health: %w",err)) }
 // Ping is the round-trip time of the lightweight health endpoint only.
 // Capability and system metadata are deliberately excluded: they are separate
 // management calls and must not inflate the network-latency figure.
 patch["latency_ms"]=int(time.Since(healthStarted).Milliseconds())
 var h struct { Version string `json:"version"`; UptimeSeconds uint64 `json:"uptimeSeconds"` }
 if err=decodeNativeAgentObject(health,&h);err!=nil { return fail(fmt.Errorf("decode AMIN Agent health: %w",err)) }
 capabilities,err:=nodeRequestBody(ctx,n,http.MethodGet,"api/v1/capabilities",nil)
 if err!=nil { return fail(fmt.Errorf("AMIN Agent capabilities: %w",err)) }
 var caps struct { XrayManagement bool `json:"xrayManagement"` }
 if err=decodeNativeAgentObject(capabilities,&caps);err!=nil { return fail(fmt.Errorf("decode AMIN Agent capabilities: %w",err)) }
 system,err:=nodeRequestBody(ctx,n,http.MethodGet,"api/v1/system",nil)
 if err!=nil { return fail(fmt.Errorf("AMIN Agent system: %w",err)) }
 var sys struct { UptimeSeconds uint64 `json:"uptimeSeconds"` }
 if err=decodeNativeAgentObject(system,&sys);err!=nil { return fail(fmt.Errorf("decode AMIN Agent system: %w",err)) }
 patch["status"]="online"
 patch["agent_version"]=h.Version
 patch["uptime_secs"]=sys.UptimeSeconds
 if patch["uptime_secs"].(uint64)==0 { patch["uptime_secs"]=h.UptimeSeconds }
 if caps.XrayManagement { patch["xray_state"]="managed" } else { patch["xray_state"]="unavailable" }
 return patch
}


// SyncNativeAgentNodeNow refreshes the panel snapshots directly from a live
// AMIN Agent. It is used by the Nodes page's explicit refresh action as well
// as by the periodic traffic synchronization job.
func SyncNativeAgentNodeNow(n model.Node) error {
	_, _, _, _, err := syncNativeAgentNode(n, time.Now().UnixMilli(), nil)
	return err
}
