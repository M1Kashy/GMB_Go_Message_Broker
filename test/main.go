package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

var sharedTransport = &http.Transport{
	MaxIdleConns:        1000,
	MaxIdleConnsPerHost: 1000,
	IdleConnTimeout:     30 * time.Second,
}

type Result struct {
	GetRTT    time.Duration
	QueueWait time.Duration
}

var (
	resultMu   sync.Mutex
	results    = make([]Result, 0, totalMessages)
	publishRTT = make([]time.Duration, 0, totalMessages)

	netErrors atomic.Int64
	emptyGets atomic.Int64
	received  atomic.Int64
	published atomic.Int64
)

func main() {
	start := time.Now()

	// ---------- Phase 1: publish ----------
	publishJobs := make(chan int, totalMessages)
	for i := range totalMessages {
		publishJobs <- i
	}
	close(publishJobs)

	var pubWG sync.WaitGroup
	for range numWorkers {
		pubWG.Add(1)
		go func() {
			defer pubWG.Done()
			client := newClient()
			for idx := range publishJobs {
				publish(client, idx)
			}
		}()
	}
	pubWG.Wait()
	fmt.Printf("Phase 1 (publish): %v  published=%d  errors=%d\n",
		time.Since(start), published.Load(), netErrors.Load())

	phase2Start := time.Now()

	// ---------- Phase 2: consume ----------
	consumeJobs := make(chan int, queuesCount)
	for i := range queuesCount {
		consumeJobs <- i
	}
	close(consumeJobs)

	var conWG sync.WaitGroup
	for range numWorkers {
		conWG.Add(1)
		go func() {
			defer conWG.Done()
			client := newClient()
			for qIdx := range consumeJobs {
				consume(client, qIdx)
			}
		}()
	}
	conWG.Wait()

	fmt.Printf("Phase 2 (consume): %v  received=%d  emptyGets=%d\n",
		time.Since(phase2Start), received.Load(), emptyGets.Load())
	fmt.Printf("Total: %v\n\n", time.Since(start))

	report()
}

func publish(client *http.Client, idx int) {
	queueID := "Some_queue_" + strconv.Itoa(idx%queuesCount)
	pubTime := time.Now()
	content := strconv.FormatInt(pubTime.UnixNano(), 10)

	body, _ := json.Marshal(Message{QueueID: queueID, Content: content})

	t0 := time.Now()
	resp, err := client.Post(baseURL+"/in/publish", "application/json", bytes.NewReader(body))
	rtt := time.Since(t0)
	if err != nil {
		netErrors.Add(1)
		return
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted {
		netErrors.Add(1)
		return
	}

	resultMu.Lock()
	publishRTT = append(publishRTT, rtt)
	resultMu.Unlock()
	published.Add(1)
}

func consume(client *http.Client, qIdx int) {
	queueID := "Some_queue_" + strconv.Itoa(qIdx)
	for {
		t0 := time.Now()
		resp, err := client.Get(baseURL + "/out/" + queueID)
		rtt := time.Since(t0)
		if err != nil {
			netErrors.Add(1)
			return
		}

		if resp.StatusCode == http.StatusNoContent {
			resp.Body.Close()
			emptyGets.Add(1)
			return // очередь опустошена (фаза 1 уже завершена)
		}

		var data ResponceDataOut
		decodeErr := json.NewDecoder(resp.Body).Decode(&data)
		resp.Body.Close()
		if decodeErr != nil {
			netErrors.Add(1)
			return
		}

		pubNano, err := strconv.ParseInt(data.Content, 10, 64)
		if err != nil {
			continue
		}
		pubTime := time.Unix(0, pubNano)

		resultMu.Lock()
		results = append(results, Result{
			GetRTT:    rtt,
			QueueWait: t0.Sub(pubTime),
		})
		resultMu.Unlock()
		received.Add(1)
	}
}

func report() {
	resultMu.Lock()
	r := results
	p := publishRTT
	resultMu.Unlock()

	waits := make([]time.Duration, len(r))
	gets := make([]time.Duration, len(r))
	for i, x := range r {
		waits[i] = x.QueueWait
		gets[i] = x.GetRTT
	}
	sortDurations(waits)
	sortDurations(gets)
	sortDurations(p)

	fmt.Println("=== Results ===")
	fmt.Printf("Published:  %d\n", published.Load())
	fmt.Printf("Received:   %d\n", received.Load())
	fmt.Printf("Empty GETs: %d\n", emptyGets.Load())
	fmt.Printf("Errors:     %d\n", netErrors.Load())
	fmt.Println()

	fmt.Println("Publish RTT (client → server → client):")
	printPercentiles(p)
	fmt.Println("\nGet RTT (client → server → client, non-empty):")
	printPercentiles(gets)
	fmt.Println("\nQueue wait (publish time → get time):")
	printPercentiles(waits)
}

func printPercentiles(d []time.Duration) {
	if len(d) == 0 {
		fmt.Println("  no data")
		return
	}
	fmt.Printf("  p50=%v  p90=%v  p95=%v  p99=%v  max=%v\n",
		pct(d, 0.50), pct(d, 0.90), pct(d, 0.95), pct(d, 0.99), d[len(d)-1])
}

func pct(d []time.Duration, p float64) time.Duration {
	if len(d) == 0 {
		return 0
	}
	idx := int(float64(len(d)-1) * p)
	if idx < 0 {
		idx = 0
	}
	return d[idx]
}

func sortDurations(d []time.Duration) {
	sort.Slice(d, func(i, j int) bool { return d[i] < d[j] })
}

func newClient() *http.Client {
	return &http.Client{
		Transport: sharedTransport,
		Timeout:   10 * time.Second,
	}
}
