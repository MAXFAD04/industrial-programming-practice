package server

import (
    "fmt"
    "net/http"
    "net/http/pprof"

    "example.com/pprof-lab/internal/work"
)

type Config struct{Mode string;N int;Timers bool}

func New(cfg Config) http.Handler {
    mux:=http.NewServeMux()
    // pprof's init registers DefaultServeMux, not this mux. Register explicitly.
    mux.HandleFunc("GET /debug/pprof/",pprof.Index)
    mux.HandleFunc("GET /debug/pprof/cmdline",pprof.Cmdline)
    mux.HandleFunc("GET /debug/pprof/profile",pprof.Profile)
    mux.HandleFunc("GET /debug/pprof/symbol",pprof.Symbol)
    mux.HandleFunc("GET /debug/pprof/trace",pprof.Trace)
    mux.HandleFunc("GET /work",func(w http.ResponseWriter,r *http.Request){
        w.Header().Set("Content-Type","text/plain; charset=utf-8")
        var result int
        func(){
            if cfg.Timers {defer work.TimeIt(fmt.Sprintf("%s Fib(%d)",cfg.Mode,cfg.N))()}
            if cfg.Mode=="fast"{result=work.FibFast(cfg.N)}else{result=work.Fib(cfg.N)}
        }()
        _,_=fmt.Fprintf(w,"%d\n",result)
    })
    mux.HandleFunc("GET /locks",func(w http.ResponseWriter,r *http.Request){
        work.LockDemo();w.Header().Set("Content-Type","text/plain; charset=utf-8");_,_=fmt.Fprintln(w,"done")
    })
    return mux
}
