---
title: Every goroutine waits, so the Go program can never go on
match: 'fatal error: all goroutines are asleep - deadlock!'
example: 'fatal error: all goroutines are asleep - deadlock!'
links:
  - https://go.dev/ref/spec#Channel_types
  - https://pkg.go.dev/sync#WaitGroup
---

## Cause
All goroutines wait for something that only another goroutine could do, like sending a
value. None of them is running, so Go stops the program.

## Fix
Look at the words in `[...]` after `goroutine 1`. They say what it waits for, and the
lines below show where.

1. `[chan send]`: nobody receives. Without a buffer, a send waits for a receiver, so send
   from another goroutine: `go func() { ch <- 1 }()`
2. `[chan receive]`: nobody sends. A `for v := range ch` loop only ends when the channel
   is closed. Close it in the goroutine that sends: `defer close(ch)`
3. `[chan receive (nil chan)]`: the channel was never made. Use `ch := make(chan int)`
4. `[sync.WaitGroup.Wait]`: a `Done` is missing. Make `defer wg.Done()` the first line of
   the goroutine. If a goroutine below is in `[chan send]`, receive its values before
   `Wait`, or call `Wait` in its own goroutine.
5. `[sync.Mutex.Lock]`: the lock is never released, or the same goroutine locks it twice.
   Write `defer mu.Unlock()` right after `mu.Lock()`

A bigger buffer, like `make(chan int, 100)`, often only hides this until there are more
values.
