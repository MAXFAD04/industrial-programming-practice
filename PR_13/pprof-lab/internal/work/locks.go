package work

import (
    "sync"
    "time"
)

// LockDemo deliberately creates contention; not a production design.
// Each call uses its own mutex, so no cross-request shared state is required.
func LockDemo() {
    var mu sync.Mutex
    var wg sync.WaitGroup
    for i:=0;i<8;i++ {
        wg.Add(1)
        go func(){
            defer wg.Done()
            for j:=0;j<20;j++ {
                mu.Lock()
                time.Sleep(time.Millisecond)
                mu.Unlock()
            }
        }()
    }
    wg.Wait()
}
