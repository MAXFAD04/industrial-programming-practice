package main

import (
    "encoding/json"
    "flag"
    "io"
    "net/http"
    "os"
    "sort"
    "sync"
    "sync/atomic"
    "time"
)
func main(){
    url:=flag.String("url","http://127.0.0.1:8080/api/v1/lab/offset?offset=90000&limit=50","URL")
    n:=flag.Int("n",2000,"Total requests");c:=flag.Int("c",16,"Concurrency");out:=flag.String("out","","JSON output")
    flag.Parse();if *n<1 || *n>1000000 || *c<1 || *c>256{flag.Usage();os.Exit(2)}
    tr:=&http.Transport{MaxIdleConns:512,MaxIdleConnsPerHost:*c};defer tr.CloseIdleConnections()
    client:=&http.Client{Transport:tr,Timeout:10*time.Second}
    durations:=make([]float64,*n);var next atomic.Int64;var failed atomic.Int64;var wg sync.WaitGroup
    started:=time.Now()
    for i:=0;i<*c;i++{wg.Add(1);go func(){defer wg.Done();for{
        idx:=next.Add(1)-1;if idx>=int64(*n){return};start:=time.Now();resp,err:=client.Get(*url)
        if err!=nil{failed.Add(1)}else{_,readErr:=io.Copy(io.Discard,resp.Body);_ = resp.Body.Close();if resp.StatusCode!=200 || readErr!=nil{failed.Add(1)}}
        durations[idx]=float64(time.Since(start).Nanoseconds())/1e6
    }}()};wg.Wait();elapsed:=time.Since(started).Seconds();sort.Float64s(durations)
    // Nearest-rank percentiles across ALL requests, including errors.
    rank:=func(p int)float64{index:=(p*len(durations)+99)/100-1;if index<0{index=0};return durations[index]}
    result:=map[string]any{"url":*url,"n":*n,"c":*c,"seconds":elapsed,"errors":failed.Load(),"error_rate":float64(failed.Load())/float64(*n),"rps":float64(*n)/elapsed,"successful_rps":float64(int64(*n)-failed.Load())/elapsed,"p95_ms_all_requests":rank(95),"p99_ms_all_requests":rank(99)}
    if err:=json.NewEncoder(os.Stdout).Encode(result);err!=nil{panic(err)}
    if *out!=""{b,err:=json.MarshalIndent(result,"","  ");if err!=nil{panic(err)};if err:=os.WriteFile(*out,b,0600);err!=nil{panic(err)}}
}
