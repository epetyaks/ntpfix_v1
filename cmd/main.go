package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"gopkg.in/yaml.v3"

	ntpfix "ntpfix_v1/internal/service"
)

type Config struct {
	Offset  int      `yaml:"offset"`
	Servers []string `yaml:"servers"`
}

func main() {
	if len(os.Args) != 2 {
		log.Fatalf("usage: %s config.yaml", os.Args[0])
	}

	cfgFile := os.Args[1]

	data, err := os.ReadFile(cfgFile)
	if err != nil {
		log.Fatal(err)
	}

	var cfg Config

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		log.Fatal(err)
	}

	if len(cfg.Servers) == 0 {
		log.Printf("no ntp servers configured")
		log.Printf("configuring default servers")
		cfg.Servers = []string{"0.ru.pool.ntp.org", "1.ru.pool.ntp.org", "2.ru.pool.ntp.org", "3.ru.pool.ntp.org"}
	}

	if cfg.Offset == 0 {
		log.Printf("no ntp offset configured; setting default -5 years")
		cfg.Offset = -5
	}

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer cancel()

	srv := ntpfix.New(
		cfg.Servers,
		cfg.Offset,
	)

	log.Printf(
		"ntpfix started, offset=%d years, servers=%d",
		cfg.Offset,
		len(cfg.Servers),
	)

	if err := srv.Run(
		ctx,
		"0.0.0.0:123",
	); err != nil {
		log.Fatal(err)
	}
}
