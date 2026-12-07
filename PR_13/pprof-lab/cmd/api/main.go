package main

import (
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"time"

	"example.com/pprof-lab/internal/server"
)

func run() error {
	mode := os.Getenv("MODE")
	if mode == "" {
		mode = "slow"
	}
	if mode != "slow" && mode != "fast" {
		return errors.New("MODE must be slow or fast")
	}
	n := 38
	if s := os.Getenv("FIB_N"); s != "" {
		var err error
		n, err = strconv.Atoi(s)
		if err != nil || n < 0 || n > 40 {
			return errors.New("FIB_N must be integer 0..40")
		}
	}
	addr := os.Getenv("APP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return errors.New("APP_ADDR must use a loopback IP, e.g. 127.0.0.1:8080")
	}
	locks := os.Getenv("PROFILE_LOCKS") == "1"
	if locks {
		runtime.SetBlockProfileRate(1)
		runtime.SetMutexProfileFraction(1)
	}
	cfg := server.Config{Mode: mode, N: n, Timers: os.Getenv("TIMERS") == "1"}
	// WriteTimeout must exceed CPU capture duration; intentionally unset in this local lab.
	srv := &http.Server{Addr: addr, Handler: server.New(cfg), ReadHeaderTimeout: 5 * time.Second}
	log.Printf("addr=%s mode=%s n=%d timers=%v locks=%v go=%s GOMAXPROCS=%d", addr, mode, n, cfg.Timers, locks, runtime.Version(), runtime.GOMAXPROCS(0))
	return srv.ListenAndServe()
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
