package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"context"

	"splitgate.dev/wincore/ownexit"
)

func envFirst(names ...string) string {
	for _, n := range names {
		if v := strings.TrimSpace(os.Getenv(n)); v != "" {
			return v
		}
	}
	return ""
}

func main() {
	cfgPath := flag.String("config", "orbit-server.json", "путь к конфигу")
	listen := flag.String("listen", "", "переопределить адрес прослушивания")
	preferIPv4 := flag.Bool("prefer-ipv4", false, "открывать только IPv4-адреса цели")
	flag.Parse()

	logger := log.New(os.Stderr, "ownserver: ", log.LstdFlags)
	cfg, err := ownexit.LoadServerConfig(*cfgPath)
	if err != nil {
		logger.Fatal(err)
	}
	dir := filepath.Dir(*cfgPath)
	resolve := func(p string) string {
		if p == "" || filepath.IsAbs(p) {
			return p
		}
		return filepath.Join(dir, p)
	}

	// Orbit передаёт настройки переменными окружения compose (listen, psk,
	// cert_file, key_file, prefer_ipv4, max_conns). Файл конфига в релиз не
	// попадает (он в .gitignore), поэтому окружение главнее файла.
	// Явные флаги командной строки главнее окружения.
	if v := envFirst("OWNEXIT_LISTEN", "listen", "LISTEN"); v != "" {
		cfg.Listen = v
	}
	if v := envFirst("OWNEXIT_PSK", "psk", "PSK"); v != "" {
		cfg.PSK = v
	}
	if v := envFirst("OWNEXIT_CERT_FILE", "cert_file", "CERT_FILE"); v != "" {
		cfg.CertFile = resolve(v)
	}
	if v := envFirst("OWNEXIT_KEY_FILE", "key_file", "KEY_FILE"); v != "" {
		cfg.KeyFile = resolve(v)
	}
	if v := envFirst("OWNEXIT_PREFER_IPV4", "prefer_ipv4", "PREFER_IPV4"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			cfg.PreferIPv4 = b
		}
	}
	if v := envFirst("OWNEXIT_MAX_CONNS", "max_conns", "MAX_CONNS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.MaxConns = n
		}
	}
	// Белый список портов цели. Без него выход пускает 80/443 и порты
	// мессенджеров, а остальное закрыто: открытый на любой порт узел
	// сканеры считают прокси. Переменная нужна, когда на узле задан свой
	// набор (файл конфига в релиз Orbit не попадает).
	if v := envFirst("OWNEXIT_ALLOW_PORTS", "allow_ports", "ALLOW_PORTS"); v != "" {
		var ports []int
		for _, part := range strings.Split(v, ",") {
			p, err := strconv.Atoi(strings.TrimSpace(part))
			if err != nil || p < 1 || p > 65535 {
				logger.Fatalf("allow_ports: %q не порт", part)
			}
			ports = append(ports, p)
		}
		cfg.AllowPorts = ports
	}

	if *listen != "" {
		cfg.Listen = *listen
	}
	preferSet := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "prefer-ipv4" {
			preferSet = true
		}
	})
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
	if len(cfg.AllowPorts) > 0 {
		fmt.Printf("ownserver: порты цели: %v\n", cfg.AllowPorts)
	} else {
		fmt.Printf("ownserver: порты цели: 80, 443, 5222, 5223, 5228 (по умолчанию)\n")
	}
	fmt.Printf("ownserver: fingerprint %s\n", srv.Fingerprint())
	fmt.Printf("ownserver: PSK берётся из окружения или конфига; в клиент копируется целиком\n")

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
