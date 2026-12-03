package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"context"

	"splitgate.dev/wincore/ownexit"
)

func main() {
	cfgPath := flag.String("config", "orbit-server.json", "путь к конфигу")
	listen := flag.String("listen", "", "переопределить адрес прослушивания")
	preferIPv4 := flag.Bool("prefer-ipv4", false, "открывать только IPv4-адреса цели")
	flag.Parse()
	preferSet := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "prefer-ipv4" {
			preferSet = true
		}
	})

	logger := log.New(os.Stderr, "ownserver: ", log.LstdFlags)
	cfg, err := ownexit.LoadServerConfig(*cfgPath)
	if err != nil {
		logger.Fatal(err)
	}
	if *listen != "" {
		cfg.Listen = *listen
	}
	if preferSet {
		cfg.PreferIPv4 = *preferIPv4
	}
	srv, err := ownexit.NewServer(cfg, logger)
	if err != nil {
		logger.Fatal(err)
	}
	abs, _ := filepath.Abs(*cfgPath)
	fmt.Printf("ownserver: конфиг %s\n", abs)
	fmt.Printf("ownserver: слушаю %s\n", cfg.Listen)
	fmt.Printf("ownserver: выход только IPv4: %v\n", cfg.PreferIPv4)
	fmt.Printf("ownserver: fingerprint %s\n", srv.Fingerprint())
	fmt.Printf("ownserver: PSK лежит в конфиге; в клиент копируется целиком\n")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ln, err := net.Listen("tcp", cfg.Listen)
	if err != nil {
		logger.Fatal(err)
	}
	logger.Printf("готов: %s", cfg.Listen)
	if err := srv.Serve(ctx, ln); err != nil {
		logger.Fatal(err)
	}
}
