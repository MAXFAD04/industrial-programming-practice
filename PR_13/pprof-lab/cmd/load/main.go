package main

import (
	"context"
	"encoding/json"
	"flag"
	"io"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	url := flag.String("url", "http://127.0.0.1:8080/work", "Target URL")
	duration := flag.Duration("duration", 45*time.Second, "Request launch window")
	concurrency := flag.Int("c", 8, "Concurrent workers")
	output := flag.String("out", "", "Optional JSON report file")
	flag.Parse()
	if *duration <= 0 || *concurrency < 1 || *concurrency > 64 {
		flag.Usage()
		os.Exit(2)
	}
	transport := &http.Transport{MaxIdleConns: 128, MaxIdleConnsPerHost: *concurrency}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 60 * time.Second}
	ctx, cancel := context.WithTimeout(context.Background(), *duration)
	defer cancel()
	var wg sync.WaitGroup
	var okCount, failCount atomic.Int64
	start := time.Now()
	for i := 0; i < *concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				default:
				}
				// In-flight requests finish after the launch window; no cancellation bias.
				resp, err := client.Get(*url)
				if err != nil {
					failCount.Add(1)
					continue
				}
				_, readErr := io.Copy(io.Discard, resp.Body)
				_ = resp.Body.Close()
				if resp.StatusCode == http.StatusOK && readErr == nil {
					okCount.Add(1)
				} else {
					failCount.Add(1)
				}
			}
		}()
	}
	wg.Wait()
	elapsed := time.Since(start).Seconds()
	report := map[string]any{"url": *url, "concurrency": *concurrency, "launch_window_seconds": duration.Seconds(), "elapsed_seconds": elapsed, "success": okCount.Load(), "errors": failCount.Load(), "successful_rps": float64(okCount.Load()) / elapsed}
	if err := json.NewEncoder(os.Stdout).Encode(report); err != nil {
		panic(err)
	}
	if *output != "" {
		f, err := os.Create(*output)
		if err != nil {
			panic(err)
		}
		if err := json.NewEncoder(f).Encode(report); err != nil {
			_ = f.Close()
			panic(err)
		}
		if err := f.Close(); err != nil {
			panic(err)
		}
	}
}
