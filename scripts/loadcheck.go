// Run against an isolated app with an empty SQLite volume.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sort"
	"sync"
	"time"
)

const (
	ticketCount = 1000
	clients     = 10
	duration    = 60 * time.Second
)

var client = &http.Client{Timeout: 5 * time.Second}

func request(method, url, token string, body []byte, output any) error {
	req, err := http.NewRequest(method, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("%s %s: %s", method, req.URL.Path, res.Status)
	}
	if output != nil {
		return json.NewDecoder(res.Body).Decode(output)
	}
	_, err = io.Copy(io.Discard, res.Body)
	return err
}

func measure(base, endpoint, token string) bool {
	type workerResult struct {
		times    []time.Duration
		failures int
		firstErr error
	}
	results := make([]workerResult, clients)
	deadline := time.Now().Add(duration)
	var wg sync.WaitGroup
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result := &results[i]
			for time.Now().Before(deadline) {
				started := time.Now()
				err := request("GET", base+endpoint, token, nil, nil)
				result.times = append(result.times, time.Since(started))
				if err != nil {
					result.failures++
					if result.firstErr == nil {
						result.firstErr = err
					}
				}
			}
		}()
	}
	wg.Wait()

	var times []time.Duration
	failures := 0
	for _, result := range results {
		times = append(times, result.times...)
		failures += result.failures
		if result.firstErr != nil {
			log.Print(result.firstErr)
		}
	}
	sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })
	p95 := times[(95*len(times)+99)/100-1]
	fmt.Printf("%s: clients=%d seconds=%d requests=%d errors=%d p95_ms=%.2f\n",
		endpoint, clients, int(duration.Seconds()), len(times), failures, float64(p95)/float64(time.Millisecond))
	return failures == 0 && p95 <= 500*time.Millisecond
}

func main() {
	base := "http://app:8080"
	if len(os.Args) > 1 {
		base = os.Args[1]
	}
	var requester, agent struct{ Token string }
	if err := request("POST", base+"/login", "", []byte(`{"username":"anna","password":"anna-lab5"}`), &requester); err != nil {
		log.Fatal(err)
	}
	if err := request("POST", base+"/login", "", []byte(`{"username":"ilya","password":"ilya-lab5"}`), &agent); err != nil {
		log.Fatal(err)
	}
	var queue []json.RawMessage
	if err := request("GET", base+"/tickets", agent.Token, nil, &queue); err != nil {
		log.Fatal(err)
	}
	if len(queue) != 0 {
		log.Fatal("load check requires an empty database")
	}
	for i := 1; i <= ticketCount; i++ {
		body := fmt.Appendf(nil, `{"title":"VPN %d","description":"Демонстрационная нагрузочная заявка","category_id":1}`, i)
		if err := request("POST", base+"/tickets", requester.Token, body, nil); err != nil {
			log.Fatal(err)
		}
	}
	fmt.Printf("Seeded %d tickets\n", ticketCount)
	listOK := measure(base, "/tickets", agent.Token)
	cardOK := measure(base, "/tickets/1", agent.Token)
	if !listOK || !cardOK {
		os.Exit(1)
	}
}
