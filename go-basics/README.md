# go-basics

Small Go programs from the Auriga Go course (Chapters 3–9).

| Program | Run |
|---|---|
| `cmd/profile` | `go run ./cmd/profile` |
| `cmd/temperature` | `go run ./cmd/temperature 37` |
| `cmd/fizzbuzz` | `go run ./cmd/fizzbuzz` |
| `cmd/safediv` | `go run ./cmd/safediv` |
| `cmd/variadic` | `go run ./cmd/variadic` |
| `cmd/wordfreq` | `go run ./cmd/wordfreq cmd/wordfreq/testdata/sample.txt` |
| `cmd/sliceshare` | `go run ./cmd/sliceshare` |
| `cmd/shapes` | `go run ./cmd/shapes` |
| `cmd/calc` | `go run ./cmd/calc 10 / 2` (use `x` or `'*'` for multiply) |
| `cmd/urlcheck` | `go run ./cmd/urlcheck cmd/urlcheck/testdata/urls.txt` |

Check: `go vet ./...` and `go test ./...`

## Note: the shared-backing-array trap

A slice does not own its data. Slicing an array (or another slice) creates a
view onto the **same** backing array, so writing through the slice changes the
original too.

```go
arr := [5]int{1, 2, 3, 4, 5}
s := arr[1:3] // [2 3], pointing into arr
s[0] = 99
fmt.Println(s, arr)
```

Output (the array changed as well):

```
slice: [99 3]
array: [1 99 3 4 5]
```

**Fix:** copy the elements into a new slice that has its own backing array.

```go
arr := [5]int{1, 2, 3, 4, 5}
c := make([]int, 2)
copy(c, arr[1:3])
c[0] = 99
fmt.Println(c, arr)
```

Output (the array is untouched):

```
slice: [99 3]
array: [1 2 3 4 5]
```

The same trap happens with `append`: if the slice still has spare capacity,
`append` writes into the shared array instead of allocating a new one.
Use `copy`, `slices.Clone`, or a full slice expression `s[low:high:high]`
when you need an independent slice.

Run `go run ./cmd/sliceshare` to see both outputs.

## Lab 9: concurrent URL checker (`cmd/urlcheck`)

Reads URLs from a file (one per line; blank lines and `#` comments are skipped)
and prints each one's HTTP status, then a summary sorted by URL.

| Flag | Default | Meaning |
|---|---|---|
| `-workers` | `5` | size of the worker pool |
| `-timeout` | `10s` | deadline for the whole run (`context.WithTimeout`) |
| `-seq` | `false` | check URLs one by one (the speed baseline) |

```bash
go run ./cmd/urlcheck -seq cmd/urlcheck/testdata/urls.txt          # sequential
go run ./cmd/urlcheck cmd/urlcheck/testdata/urls.txt               # 5 workers
go run ./cmd/urlcheck -timeout=1ms cmd/urlcheck/testdata/urls.txt  # all TIMEOUT
go run -race ./cmd/urlcheck cmd/urlcheck/testdata/urls.txt         # race check
go test -race ./cmd/urlcheck
```

How it works: `main` feeds a `jobs` channel and closes it when every URL has
been sent. Each worker ranges over `jobs` and sends a `Result` on `results`.
A separate goroutine runs `wg.Wait()` and then closes `results`, so the
collecting loop ends cleanly with no deadlock and no send on a closed channel.
Every request is built with `http.NewRequestWithContext`, so when the run's
deadline passes, in-flight and pending requests fail with
`context.DeadlineExceeded` and are reported as `TIMEOUT`.

Results with the 20 URLs in `testdata/urls.txt`:

| Mode | Time |
|---|---|
| `-seq` | 9.37s |
| `-workers 5` | 4.31s (bounded by the 3s `httpbin.org/delay/3` URL) |
| `-timeout=1ms` | 1ms, all 20 reported as `TIMEOUT` |

The race detector needs cgo, so a C compiler (`gcc`) must be installed:
`sudo apt install gcc`.
