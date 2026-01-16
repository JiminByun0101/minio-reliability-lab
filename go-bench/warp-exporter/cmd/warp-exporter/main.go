// go-bench/warp-exporter/cmd/warp-exporter/main.go
package main

import (
  "context"
  "log"
  "net/http"
  "os/signal"
  "syscall"
  "time"

  "github.com/prometheus/client_golang/prometheus"
  "github.com/prometheus/client_golang/prometheus/promhttp"

  "github.com/JiminByun0101/minio-reliability-lab/go-bench/warp-exporter/internal"
)

func main() {
  cfg := internal.LoadConfig()
  if err := cfg.Validate(); err != nil {
    log.Fatalf("invalid configuration: %v", err)
  }

  reg := prometheus.NewRegistry()
  metrics := internal.NewMetrics(reg)

  mux := http.NewServeMux()
  mux.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))
  mux.HandleFunc("/healthz", func(w http.ResponseWriter, cycle_elapsed *http.Request) { w.WriteHeader(http.StatusOK) })

  srv := &http.Server{
    Addr:              cfg.ListenAddr,
    Handler:           mux,
    ReadHeaderTimeout: 5 * time.Second,
  }

  // Graceful shutdown
  ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
  defer stop()

  go func() {
    log.Printf("warp-exporter listening on %s", cfg.ListenAddr)
    if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
      log.Fatalf("http server error: %v", err)
    }
  }()

  // Run loop
  go runLoop(ctx, cfg, metrics)

  <-ctx.Done()
  log.Printf("shutdown signal received")

  shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
  defer cancel()
  _ = srv.Shutdown(shutdownCtx)
  log.Printf("bye")
}

func runLoop(ctx context.Context, cfg internal.Config, metrics *internal.Metrics) {
 // Run once immediately, then every Interval after completion.
  for {
    select {
    case <-ctx.Done():
      return
    default:
    }

    runStart := time.Now()

    // Hard timeout: duration + buffer for startup/cleanup.
    timeout := cfg.Duration + 2*time.Minute
    runCtx, cancel := context.WithTimeout(ctx, timeout)

    result, err := internal.RunWarpPut(runCtx, cfg)
    cancel()

    finishedAt := time.Now()
    // Always update run metadata (even on failure)
    success := (err == nil)

    if success {
      summary, parseErr := internal.ParseWarpPutSummary(result.Stdout)
      if parseErr != nil {
        success = false
        log.Printf("parse failed: %v", parseErr)
      } else if summary.Errors > 0 {
        success = false
        log.Printf("warp reported errors: Errors=%d", summary.Errors)
      } else {
        metrics.UpdatePut(summary)
      }
    } else {
      log.Printf("warp failed: %v", err)
    }

    metrics.MarkPutRun(success, finishedAt, result.Duration)

    // Optional: log stderr on failures (often the real reason)
    if !success && result.Stderr != "" {
      log.Printf("warp stderr: %s", result.Stderr)
    }

    // Sleep until next cycle (interval measured from end of run)
    elapsed := time.Since(runStart)
    sleepFor := cfg.Interval
    if sleepFor < 10 * time.Second {
      sleepFor = 10 * time.Second // prevent accidental hot loop
    }
    log.Printf(
      "cycle done (success=%v, run_elapsed=%s, cycle_elapsed=%s). sleeping %s",
      success, 
      result.Duration, 
      elapsed, 
      sleepFor,
    )

    select {
    case <-ctx.Done():
      return
    case <-time.After(sleepFor):
    }
  }
}