package main

import (
	"context"
	"os/signal"
	"syscall"

	"github.com/serpiko-git/wsl-pasteshot-cli/cmd"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	cmd.ExecuteContext(ctx)
}
