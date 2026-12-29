package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/conductor-sdk/conductor-go/sdk/model"
)

func TestExecuteIsSafeForConcurrentUse(t *testing.T) {
	silenceStdout(t)
	w := NewSimulatedTaskWorker("go_worker_test", "test", 0, 20, 100)

	var (
		wg         sync.WaitGroup
		calls      atomic.Int64
		panicked   atomic.Bool
		once       sync.Once
		firstPanic string
	)
	deadline := time.Now().Add(time.Second)
	goroutines := 4 * runtime.GOMAXPROCS(0)
	for range goroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() {
				if p := recover(); p != nil {
					once.Do(func() { firstPanic = fmt.Sprintf("%v\n%s", p, debug.Stack()) })
					panicked.Store(true)
				}
			}()
			for !panicked.Load() && time.Now().Before(deadline) {
				id := strconv.FormatInt(calls.Add(1), 10)
				task := &model.Task{TaskId: id, InputData: map[string]interface{}{"delayType": "wait"}}
				if _, err := w.Execute(task); err != nil {
					t.Errorf("Execute(%s): %v", id, err)
					return
				}
			}
		}()
	}
	wg.Wait()

	if panicked.Load() {
		t.Fatalf("Execute panicked after %d calls from %d goroutines: %s", calls.Load(), goroutines, firstPanic)
	}
	t.Logf("%d calls from %d goroutines, no panic", calls.Load(), goroutines)
}

func silenceStdout(t *testing.T) {
	t.Helper()
	devNull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = devNull
	t.Cleanup(func() {
		os.Stdout = stdout
		_ = devNull.Close()
	})
}
