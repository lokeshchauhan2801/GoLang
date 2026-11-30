// Command urlcheck reads URLs from a file and reports each one's HTTP status.
//
// By default it checks URLs concurrently with a bounded worker pool. Use -seq
// to check them one by one, as a baseline for comparing speed.
//
//	go run ./cmd/urlcheck [-workers 5] [-timeout 10s] [-seq] cmd/urlcheck/testdata/urls.txt
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

// Result is the outcome of checking a single URL.
type Result struct {
	URL      string
	Status   int // HTTP status code, 0 if the request failed
	Err      error
	Duration time.Duration
}

// String formats a result as one line of output.
func (r Result) String() string {
	switch {
	case errors.Is(r.Err, context.DeadlineExceeded):
		return fmt.Sprintf("%-45s TIMEOUT  (%v)", r.URL, r.Duration.Round(time.Millisecond))
	case r.Err != nil:
		return fmt.Sprintf("%-45s ERROR    %v", r.URL, r.Err)
	default:
		return fmt.Sprintf("%-45s %d      (%v)", r.URL, r.Status, r.Duration.Round(time.Millisecond))
	}
}

func main() {
	workers := flag.Int("workers", 5, "number of concurrent workers")
	timeout := flag.Duration("timeout", 10*time.Second, "deadline for the whole run")
	seq := flag.Bool("seq", false, "check URLs one by one instead of concurrently")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "usage: urlcheck [flags] <file>\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	if *workers < 1 {
		fmt.Fprintln(os.Stderr, "urlcheck: -workers must be at least 1")
		os.Exit(2)
	}

	urls, err := readURLs(flag.Arg(0))
	if err != nil {
		fmt.Fprintln(os.Stderr, "urlcheck:", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	client := &http.Client{}
	start := time.Now()

	var results []Result
	if *seq {
		fmt.Printf("Checking %d URLs sequentially (timeout %v)\n\n", len(urls), *timeout)
		results = checkSequential(ctx, client, urls)
	} else {
		fmt.Printf("Checking %d URLs with %d workers (timeout %v)\n\n", len(urls), *workers, *timeout)
		results = checkConcurrent(ctx, client, urls, *workers)
	}
	elapsed := time.Since(start)

	printSummary(results, elapsed)
}

// readURLs returns the non-empty, non-comment lines of the file at path.
func readURLs(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var urls []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		urls = append(urls, line)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	return urls, nil
}

// check performs one GET request bound to ctx and returns its result.
func check(ctx context.Context, client *http.Client, url string) Result {
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Result{URL: url, Err: err}
	}

	resp, err := client.Do(req)
	d := time.Since(start)
	if err != nil {
		// If the run's deadline has passed, report a timeout regardless of
		// which layer (dial, TLS, read) noticed it first.
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		return Result{URL: url, Err: err, Duration: d}
	}
	resp.Body.Close()
	return Result{URL: url, Status: resp.StatusCode, Duration: d}
}

// checkSequential checks each URL in turn. It is the baseline for speed.
func checkSequential(ctx context.Context, client *http.Client, urls []string) []Result {
	results := make([]Result, 0, len(urls))
	for _, u := range urls {
		r := check(ctx, client, u)
		fmt.Println(r)
		results = append(results, r)
	}
	return results
}

// checkConcurrent checks URLs with a pool of n workers.
//
// The main goroutine sends work on jobs and closes it when done. Workers send
// on results; a separate goroutine closes results once every worker has
// returned, so the range loop below ends without a deadlock and no one ever
// sends on a closed channel.
func checkConcurrent(ctx context.Context, client *http.Client, urls []string, n int) []Result {
	jobs := make(chan string)
	results := make(chan Result)

	var wg sync.WaitGroup
	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for u := range jobs {
				results <- check(ctx, client, u)
			}
		}()
	}

	go func() {
		for _, u := range urls {
			jobs <- u
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	// Only this goroutine touches out, so it needs no lock.
	out := make([]Result, 0, len(urls))
	for r := range results {
		fmt.Println(r)
		out = append(out, r)
	}
	return out
}

// printSummary prints results sorted by URL, followed by totals.
func printSummary(results []Result, elapsed time.Duration) {
	sort.Slice(results, func(i, j int) bool { return results[i].URL < results[j].URL })

	var ok, failed, timedOut int
	for _, r := range results {
		switch {
		case errors.Is(r.Err, context.DeadlineExceeded):
			timedOut++
		case r.Err != nil || r.Status >= 400:
			failed++
		default:
			ok++
		}
	}

	fmt.Println("\nSummary (sorted by URL)")
	fmt.Println(strings.Repeat("-", 60))
	for _, r := range results {
		fmt.Println(r)
	}
	fmt.Println(strings.Repeat("-", 60))
	fmt.Printf("%d checked: %d ok, %d failed, %d timed out in %v\n",
		len(results), ok, failed, timedOut, elapsed.Round(time.Millisecond))
}
