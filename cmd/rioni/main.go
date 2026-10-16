// Copyright (c) 2026 Andrey Senov
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"

	"github.com/AndreySenov/rioni/internal/cert"
	"github.com/AndreySenov/rioni/internal/cfg"
	"github.com/AndreySenov/rioni/internal/dns"
	"github.com/AndreySenov/rioni/internal/doh"
	"github.com/AndreySenov/rioni/internal/logx"
	"github.com/AndreySenov/rioni/internal/relay"
	"golang.org/x/sync/errgroup"
)

func main() {
	versionFlag := flag.Bool("version", false, "print version and exit")
	flag.String("config", "", "path to config file")
	flag.Parse()

	version := readVersion()
	if *versionFlag {
		fmt.Println(version)
		os.Exit(0)
	}

	configFlag := flag.Lookup("config")

	config, err := readConfig(configFlag)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "failed to read config, shutting down: %v\n", err)
		os.Exit(1)
	}

	err = cfg.Check(config)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "invalid config, shutting down: %v\n", err)
		os.Exit(1)
	}

	baseLogger := logx.NewLog(config.Rioni.Log.Format(), "rioni", version)
	slog.SetDefault(baseLogger)

	logger := baseLogger.With(logx.ComponentKey, "main")

	logger.Info("starting Rioni")

	serverConfig := config.Rioni.Server
	anyServerEnabled := serverConfig.Http.IsEnabled() || serverConfig.Dns.IsEnabled()
	if !anyServerEnabled {
		logger.Error("no servers are enabled, shutting down")
		os.Exit(1)
	}

	if serverConfig.Http.IsEnabled() {
		if err := cert.Check(serverConfig.Http.Tls); err != nil {
			logger.Error("TLS certificate error, shutting down", "error", err)
			os.Exit(1)
		}
	}

	if err := run(logger, baseLogger, config.Rioni); err != nil {
		logger.Error("server error, shutting down", "error", err)
		os.Exit(1)
	}

	logger.Info("shutdown complete")
}

func run(logger, baseLogger *slog.Logger, config cfg.Rioni) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Deferred after stop, so it runs first and the final stop() does not log.
	stopLog := context.AfterFunc(ctx, func() { logger.Info("shutdown requested") })
	defer stopLog()

	dnsRelay := relay.NewRelay(config)
	g, gctx := errgroup.WithContext(ctx)

	if httpConfig := config.Server.Http; httpConfig.IsEnabled() {
		dohServer := doh.NewServer(baseLogger, httpConfig, dnsRelay)
		g.Go(func() error {
			logger.Info("starting DNS-over-HTTPS server", "address", httpConfig.Address())
			if err := dohServer.Run(gctx); err != nil {
				return fmt.Errorf("DNS-over-HTTPS server: %w", err)
			}
			return nil
		})
	}

	if dnsConfig := config.Server.Dns; dnsConfig.IsEnabled() {
		dnsServer := dns.NewServer(baseLogger, dnsConfig, dnsRelay)
		g.Go(func() error {
			logger.Info("starting DNS server", "address", dnsConfig.Address())
			if err := dnsServer.Run(gctx); err != nil {
				return fmt.Errorf("DNS server: %w", err)
			}
			return nil
		})
	}

	return g.Wait()
}

func readVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok {
		if info.Main.Version != "" {
			return info.Main.Version
		}
	}
	return "unknown"
}

func readConfig(configFlag *flag.Flag) (cfg.Config, error) {
	path, ok := os.LookupEnv(cfg.EnvRioniConfigFile)
	if ok && path == "" {
		_, _ = fmt.Fprintf(os.Stderr, "warning: environment variable %s is set but empty, ignored\n", cfg.EnvRioniConfigFile)
	}

	if path == "" {
		if configFlag != nil {
			path = configFlag.Value.String()
		}
	}

	if path == "" {
		return cfg.ReadEnv()
	}

	config, err := cfg.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			_, _ = fmt.Fprintf(os.Stderr, "warning: config file %s does not exist\n", path)
			return cfg.ReadEnv()
		}
		return cfg.Config{}, err
	}

	return cfg.ReadEnvToTarget(config)
}
