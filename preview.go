package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/mhsanaei/3x-ui/v2/web"
	"github.com/mhsanaei/3x-ui/v2/web/global"
)

// runPreviewServer serves the embedded UI against an isolated database. It
// deliberately does not start the subscription listener, VPN daemons, Xray,
// host networking services, provisioning, migrations, or the control socket.
func runPreviewServer() {
	server := web.NewServer()
	// Controllers created during Start register their periodic tasks through
	// global.GetWebServer(). Register the preview server before Start initializes
	// the router, just as the normal production startup path does.
	global.SetWebServer(server)
	if err := server.Start(); err != nil {
		log.Fatalf("Error starting AMIN preview web server: %v", err)
	}
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)
	<-sigCh
	if err := server.Stop(); err != nil {
		log.Printf("AMIN preview shutdown: %v", err)
	}
}
