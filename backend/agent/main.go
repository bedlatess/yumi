package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/yumi/agent/collector"
	"github.com/yumi/agent/config"
	wsclient "github.com/yumi/agent/ws"
)

func main() {
	cfg := config.Load()

	if cfg.Token == "" {
		log.Fatal("YUMI_TOKEN environment variable is required")
	}

	if len(cfg.ServerURLs) == 0 {
		log.Fatal("YUMI_SERVER_URLS environment variable is required (comma-separated list)")
	}

	log.Printf("Yumi Agent starting: name=%s, servers=%v, interval=%ds",
		cfg.Name, cfg.ServerURLs, cfg.Interval)

	col := collector.New()

	client := wsclient.NewClient(cfg.ServerURLs, cfg.Token, cfg.Name, cfg.Interval, col)
	client.Start()

	log.Println("Agent started, broadcasting to all configured servers")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down agent...")
	client.Stop()
	log.Println("Agent stopped")
}
