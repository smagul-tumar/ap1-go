# Week 3 — Concurrency in Go

## Explanation

In `CountChannels`, the producer is the only goroutine sending into `jobs`, so it calls `defer close(jobs)` when it finishes sending all books (or stops early on cancellation). Because multiple workers send into `results`, none of them may close it safely; instead, a separate coordinator goroutine waits for all workers with `wg.Wait()` and then calls `close(results)` so the main loop over `results` can terminate cleanly. In `CountMutex`, `mu.Lock()` and `mu.Unlock()` protect the single critical line `total++`, ensuring only one goroutine reads, increments, and writes the shared counter at a time so no updates are lost. When cancellation occurs, `ctx.Done()` is closed: the producer stops sending and closes `jobs`, and each worker exits either because `<-ctx.Done()` becomes ready in its `select` or because `for b := range jobs` ends after `jobs` is closed.

## Outputs

### Step 7.6 — Compare counts (`go run -race .`)

```text
sequential: 325
channels:   325 <nil>
mutex:      325
all equal:  true
```

### Step 7.7 — Race detector on racy version (`go run -race . -mode=racy`)

```text
==================
WARNING: DATA RACE
Read at 0x00c00015bd78 by goroutine 10:
  main.countRacy.func1()
      /Users/tumar/.gemini/antigravity/scratch/ap1-go/week03/main.go:26 +0xe8
  main.countRacy.gowrap1()
      /Users/tumar/.gemini/antigravity/scratch/ap1-go/week03/main.go:29 +0x50

Previous write at 0x00c00015bd78 by goroutine 9:
  main.countRacy.func1()
      /Users/tumar/.gemini/antigravity/scratch/ap1-go/week03/main.go:26 +0xf8
  main.countRacy.gowrap1()
      /Users/tumar/.gemini/antigravity/scratch/ap1-go/week03/main.go:29 +0x50

Goroutine 10 (running) created at:
  main.countRacy()
      /Users/tumar/.gemini/antigravity/scratch/ap1-go/week03/main.go:22 +0x9c
  main.main()
      /Users/tumar/.gemini/antigravity/scratch/ap1-go/week03/main.go:44 +0x138

Goroutine 9 (finished) created at:
  main.countRacy()
      /Users/tumar/.gemini/antigravity/scratch/ap1-go/week03/main.go:22 +0x9c
  main.main()
      /Users/tumar/.gemini/antigravity/scratch/ap1-go/week03/main.go:44 +0x138
==================
==================
WARNING: DATA RACE
Write at 0x00c00015bd78 by goroutine 8:
  main.countRacy.func1()
      /Users/tumar/.gemini/antigravity/scratch/ap1-go/week03/main.go:26 +0xf8
  main.countRacy.gowrap1()
      /Users/tumar/.gemini/antigravity/scratch/ap1-go/week03/main.go:29 +0x50

Previous write at 0x00c00015bd78 by goroutine 10:
  main.countRacy.func1()
      /Users/tumar/.gemini/antigravity/scratch/ap1-go/week03/main.go:26 +0xf8
  main.countRacy.gowrap1()
      /Users/tumar/.gemini/antigravity/scratch/ap1-go/week03/main.go:29 +0x50

Goroutine 8 (running) created at:
  main.countRacy()
      /Users/tumar/.gemini/antigravity/scratch/ap1-go/week03/main.go:22 +0x9c
  main.main()
      /Users/tumar/.gemini/antigravity/scratch/ap1-go/week03/main.go:44 +0x138

Goroutine 10 (running) created at:
  main.countRacy()
      /Users/tumar/.gemini/antigravity/scratch/ap1-go/week03/main.go:22 +0x9c
  main.main()
      /Users/tumar/.gemini/antigravity/scratch/ap1-go/week03/main.go:44 +0x138
==================
racy: 270
Found 2 data race(s)
exit status 66
```

### Step 7.8 — Cancellation demo (`go run . -mode=cancel`)

```text
counted before stop: true
error: context canceled
all workers exited: true
```
