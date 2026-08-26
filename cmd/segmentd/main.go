package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/LYH2263/go-segment"
	"github.com/LYH2263/go-segment/console"
)

func main() {
	addr := ":8231"
	if v := os.Getenv("SEGMENTD_ADDR"); v != "" {
		addr = v
	}
	st := segment.New()
	srv := console.NewServer(st, addr)
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	log.Printf("segmentd listening on %s", addr)
	if err := srv.Start(ctx); err != nil && err != context.Canceled {
		log.Fatalf("server: %v", err)
	}
	_ = st.Close()
}
