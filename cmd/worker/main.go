package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/puppe1990/cais/pkg/cais"
	caisjobs "github.com/puppe1990/cais/pkg/cais/jobs"

	appenv "github.com/puppe1990/atelie/internal/env"
	appjobs "github.com/puppe1990/atelie/internal/jobs"
	"github.com/puppe1990/atelie/internal/store"
)

func main() {
	queues := flag.String("queues", "default", "comma-separated queue names")
	concurrency := flag.Int("concurrency", 2, "worker goroutines")
	flag.Parse()

	if err := run(*queues, *concurrency); err != nil {
		log.Fatal(err)
	}
}

func run(queues string, concurrency int) error {
	appenv.LoadDotEnv(".env")
	cfg := cais.Load()
	s, err := store.NewSQLiteStore(cfg.DBPath, cfg.Env)
	if err != nil {
		return err
	}
	defer func() { _ = s.Close() }()

	if err := caisjobs.EnsureSchema(s.DB()); err != nil {
		return err
	}

	reg := caisjobs.NewRegistry()
	appjobs.RegisterAll(reg, s.DB(), s)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	worker := caisjobs.NewWorker(caisjobs.WorkerConfig{
		Store:       caisjobs.NewStore(s.DB()),
		Registry:    reg,
		Queues:      splitQueues(queues),
		Concurrency: concurrency,
	})
	log.Printf("=> Worker started (queues=%s, concurrency=%d)", queues, concurrency)
	if err := worker.Run(ctx); err != nil && err != context.Canceled {
		return err
	}
	return nil
}

func splitQueues(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	if len(out) == 0 {
		return []string{caisjobs.DefaultQueue}
	}
	return out
}
