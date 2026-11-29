package job

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/xtls/xray-core/app/proxyman/command"
	statscommand "github.com/xtls/xray-core/app/stats/command"
	"github.com/xtls/xray-core/common/serial"
	"github.com/xtls/xray-core/common/protocol"
	"github.com/xtls/xray-core/proxy/vless"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// withSSHXrayAPI opens the Xray API, which must listen on the node's loopback
// interface, through the already host-key-verified SSH connection.
func withSSHXrayAPI(ctx context.Context, cfg SSHNodeConfig, fn func(command.HandlerServiceClient) error) error {
	sshClient, err := DialSSHNode(cfg)
	if err != nil { return err }
	defer sshClient.Close()

	dialCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	conn, err := grpc.DialContext(dialCtx, "passthrough:///amin-xray-api",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return sshClient.Dial("tcp", "127.0.0.1:10087")
		}),
		grpc.WithBlock(),
	)
	if err != nil { return fmt.Errorf("connect to Xray API through SSH: %w", err) }
	defer conn.Close()
	return fn(command.NewHandlerServiceClient(conn))
}

// SSHXrayAddVLESSClient adds a VLESS account to an existing live inbound.
// The caller is responsible for persisting the same account in config.json.
func SSHXrayAddVLESSClient(ctx context.Context, cfg SSHNodeConfig, tag, email, id, flow string) error {
	tag, email, id = strings.TrimSpace(tag), strings.TrimSpace(email), strings.TrimSpace(id)
	if tag == "" || email == "" || id == "" { return fmt.Errorf("inbound tag, email and client UUID are required") }
	if flow != "" && flow != "xtls-rprx-vision" { return fmt.Errorf("unsupported VLESS flow") }
	return withSSHXrayAPI(ctx, cfg, func(client command.HandlerServiceClient) error {
		user := &protocol.User{Level: 0, Email: email, Account: serial.ToTypedMessage(&vless.Account{Id: id, Flow: flow})}
		_, err := client.AlterInbound(ctx, &command.AlterInboundRequest{
			Tag: tag,
			Operation: serial.ToTypedMessage(&command.AddUserOperation{User: user}),
		})
		if err != nil { return fmt.Errorf("Xray rejected VLESS client: %w", err) }
		return nil
	})
}

// SSHXrayRemoveClient removes an account by its email from a live inbound.
func SSHXrayRemoveClient(ctx context.Context, cfg SSHNodeConfig, tag, email string) error {
	tag, email = strings.TrimSpace(tag), strings.TrimSpace(email)
	if tag == "" || email == "" { return fmt.Errorf("inbound tag and email are required") }
	return withSSHXrayAPI(ctx, cfg, func(client command.HandlerServiceClient) error {
		_, err := client.AlterInbound(ctx, &command.AlterInboundRequest{
			Tag: tag,
			Operation: serial.ToTypedMessage(&command.RemoveUserOperation{Email: email}),
		})
		if err != nil { return fmt.Errorf("Xray rejected client removal: %w", err) }
		return nil
	})
}


// SSHXrayClientStats contains cumulative per-user counters and Xray's current
// online-user list. Counters are cumulative; callers must calculate deltas.
type SSHXrayClientStats struct {
	Up int64
	Down int64
}

// parseSSHXrayStats converts Xray's user>>>email>>>traffic>>>direction counters
// into a normalized email-keyed map. Unknown stat names are intentionally ignored.
func parseSSHXrayStats(stats []*statscommand.Stat) map[string]SSHXrayClientStats {
	result := make(map[string]SSHXrayClientStats)
	for _, stat := range stats {
		if stat == nil { continue }
		parts := strings.Split(stat.Name, ">>>")
		if len(parts) != 4 || parts[0] != "user" || parts[2] != "traffic" { continue }
		email := strings.ToLower(strings.TrimSpace(parts[1]))
		if email == "" { continue }
		value := result[email]
		switch parts[3] {
		case "uplink":
			if stat.Value > value.Up { value.Up = stat.Value }
		case "downlink":
			if stat.Value > value.Down { value.Down = stat.Value }
		default:
			continue
		}
		result[email] = value
	}
	return result
}

// SSHXrayQueryClientStats reads cumulative user traffic and currently online
// users through the same loopback-only, host-key-verified SSH tunnel as HandlerService.
func SSHXrayQueryClientStats(ctx context.Context, cfg SSHNodeConfig) (map[string]SSHXrayClientStats, map[string]bool, error) {
	sshClient, err := DialSSHNode(cfg)
	if err != nil { return nil, nil, err }
	defer sshClient.Close()

	dialCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	conn, err := grpc.DialContext(dialCtx, "passthrough:///amin-xray-stats",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return sshClient.Dial("tcp", "127.0.0.1:10087")
		}),
		grpc.WithBlock(),
	)
	if err != nil { return nil, nil, fmt.Errorf("connect to Xray StatsService through SSH: %w", err) }
	defer conn.Close()

	client := statscommand.NewStatsServiceClient(conn)
	query, err := client.QueryStats(ctx, &statscommand.QueryStatsRequest{Pattern: "user>>>", Reset_: false})
	if err != nil { return nil, nil, fmt.Errorf("query Xray user traffic stats: %w", err) }
	onlineResponse, err := client.GetAllOnlineUsers(ctx, &statscommand.GetAllOnlineUsersRequest{})
	if err != nil { return nil, nil, fmt.Errorf("query Xray online users: %w", err) }

	online := make(map[string]bool, len(onlineResponse.Users))
	for _, user := range onlineResponse.Users {
		user = strings.ToLower(strings.TrimSpace(user))
		user = strings.TrimPrefix(user, "user>>>")
		if user != "" { online[user] = true }
	}
	return parseSSHXrayStats(query.Stat), online, nil
}
