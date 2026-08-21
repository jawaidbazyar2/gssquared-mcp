package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gssquared/gssquared-mcp/internal/mcpserver"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	log.SetOutput(os.Stderr)
	log.SetFlags(0)

	bin := flag.String("gs2-bin", os.Getenv("GS2_BIN"), "path to GSSquared binary (or GS2_BIN)")
	cwd := flag.String("gs2-cwd", os.Getenv("GS2_CWD"), "working directory for GSSquared (or GS2_CWD)")
	socket := flag.String("socket", os.Getenv("GS2_DEBUG_SOCKET"), "attach to existing debug socket instead of launching")
	flag.Parse()

	sess := mcpserver.NewSession(mcpserver.Config{
		GS2Bin:       *bin,
		GS2Cwd:       *cwd,
		AttachSocket: *socket,
	})
	defer sess.Shutdown()

	server := mcpserver.NewServer(sess)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := server.Run(ctx, &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
