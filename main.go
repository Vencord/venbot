package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"venbotgo/internal/bot"
	"venbotgo/internal/command"
	"venbotgo/internal/config"
)

func main() {
	path := flag.String("config", "config.toml", "TOML configuration file")
	register := flag.Bool("register", false, "replace the configured application's global commands and exit")
	preview := flag.Bool("commands", false, "print enabled registration payloads offline and exit")
	flag.Parse()

	cfg, err := config.Load(*path)
	if err != nil {
		log.Fatal(err)
	}

	registry := command.New(cfg)
	if *preview {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")

		if err := encoder.Encode(registry.Registration()); err != nil {
			log.Fatal(err)
		}

		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := bot.Run(ctx, cfg.Bot, registry, *register); err != nil {
		log.Fatal(err)
	}
}
