package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

type LoadTestResult struct {
	TotalRequests      int64
	SuccessfulRequests int64
	FailedRequests     int64
	TotalDuration      time.Duration
	MinLatency         time.Duration
	MaxLatency         time.Duration
	P50Latency         time.Duration
	P95Latency         time.Duration
	P99Latency         time.Duration
	Latencies          []time.Duration
}

type LoadTestConfig struct {
	TargetURL      string
	RPS            int
	Duration       time.Duration
	TestDataPath   string
	Concurrency    int
	SuccessRateSLI float64
	LatencySLI     time.Duration
}

func RunLoadTest(config LoadTestConfig) *LoadTestResult {
	result := &LoadTestResult{
		Latencies:  make([]time.Duration, 0, int(config.Duration.Seconds())*config.RPS),
		MinLatency: time.Hour,
	}

	var latenciesMutex sync.Mutex
	requestInterval := time.Second / time.Duration(config.RPS)

	startTime := time.Now()
	endTime := startTime.Add(config.Duration)

	var wg sync.WaitGroup
	requestID := int64(0)
	prIDCounter := int64(0)
	createdPRsQueue := make([]string, 0, 100)
	var prMutex sync.Mutex

	requestsChan := make(chan struct{}, config.RPS*10)

	wg.Add(1)
	go runRequestGenerator(requestsChan, requestInterval, endTime, &wg)

	testRunID := fmt.Sprintf("%d", time.Now().UnixNano())
	for i := 0; i < config.Concurrency; i++ {
		wg.Add(1)
		go runWorker(i, &requestID, &prIDCounter, requestsChan, config.TargetURL, testRunID, result, &latenciesMutex, &prMutex, &createdPRsQueue, &wg)
	}

	wg.Wait()
	result.TotalDuration = time.Since(startTime)

	result.CalculatePercentiles()

	return result
}

func runRequestGenerator(requestsChan chan<- struct{}, requestInterval time.Duration, endTime time.Time, wg *sync.WaitGroup) {
	defer wg.Done()
	defer close(requestsChan)

	ticker := time.NewTicker(requestInterval)
	defer ticker.Stop()

	durationUntilEnd := time.Until(endTime)
	if durationUntilEnd <= 0 {
		return
	}

	timeoutTimer := time.NewTimer(durationUntilEnd)
	defer timeoutTimer.Stop()

	for {
		select {
		case <-ticker.C:
			if time.Now().After(endTime) || time.Now().Equal(endTime) {
				return
			}
			select {
			case requestsChan <- struct{}{}:
			default:
			}
		case <-timeoutTimer.C:
			return
		}
	}
}

func runWorker(workerID int, requestID *int64, prIDCounter *int64, requestsChan <-chan struct{}, targetURL, testRunID string, result *LoadTestResult, latenciesMutex *sync.Mutex, prMutex *sync.Mutex, createdPRsQueue *[]string, wg *sync.WaitGroup) {
	defer wg.Done()
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("Worker %d panicked: %v\n", workerID, r)
		}
	}()

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	for range requestsChan {
		reqID := atomic.AddInt64(requestID, 1)
		reqStart := time.Now()

		req, prID := createTestRequest(targetURL, int(reqID), workerID, prIDCounter, testRunID, prMutex, createdPRsQueue)
		if req == nil {
			continue
		}

		resp, err := client.Do(req)
		latency := time.Since(reqStart)

		recordLatency(latency, result, latenciesMutex)
		atomic.AddInt64(&result.TotalRequests, 1)

		handleResponse(req, resp, err, prID, result, prMutex, createdPRsQueue)
	}
}

func handleResponse(req *http.Request, resp *http.Response, err error, prID string, result *LoadTestResult, prMutex *sync.Mutex, createdPRsQueue *[]string) {
	if err != nil {
		atomic.AddInt64(&result.FailedRequests, 1)
		if atomic.LoadInt64(&result.FailedRequests) <= 5 {
			fmt.Printf("[ERROR] Request failed: %s %s - %v\n", req.Method, req.URL.Path, err)
		}
		return
	}

	if resp == nil {
		atomic.AddInt64(&result.SuccessfulRequests, 1)
		return
	}

	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}()

	if resp.StatusCode >= 400 {
		atomic.AddInt64(&result.FailedRequests, 1)
		if atomic.LoadInt64(&result.FailedRequests) <= 5 {
			bodyBytes := make([]byte, 256)
			n, _ := resp.Body.Read(bodyBytes)
			fmt.Printf("[ERROR] Request failed: %s %s - Status: %d, Body: %s\n", req.Method, req.URL.Path, resp.StatusCode, string(bodyBytes[:n]))
		}
		return
	}

	atomic.AddInt64(&result.SuccessfulRequests, 1)
	if prID != "" && req.Method == "POST" && req.URL.Path == "/pullRequest/create" {
		addPRToQueue(prID, prMutex, createdPRsQueue)
	}
}

func addPRToQueue(prID string, prMutex *sync.Mutex, createdPRsQueue *[]string) {
	prMutex.Lock()
	defer prMutex.Unlock()
	*createdPRsQueue = append(*createdPRsQueue, prID)
	if len(*createdPRsQueue) > 50 {
		*createdPRsQueue = (*createdPRsQueue)[len(*createdPRsQueue)-50:]
	}
}

func recordLatency(latency time.Duration, result *LoadTestResult, latenciesMutex *sync.Mutex) {
	latenciesMutex.Lock()
	defer latenciesMutex.Unlock()

	result.Latencies = append(result.Latencies, latency)
	if latency < result.MinLatency {
		result.MinLatency = latency
	}
	if latency > result.MaxLatency {
		result.MaxLatency = latency
	}
}

func createTestRequest(baseURL string, requestID, workerID int, prIDCounter *int64, testRunID string, prMutex *sync.Mutex, createdPRsQueue *[]string) (*http.Request, string) {
	teamName := fmt.Sprintf("team_%d", (workerID%20)+1)

	switch requestID % 10 {
	case 0, 1, 2, 3, 4:
		req, _ := http.NewRequest("GET", baseURL+"/stats", nil)
		return req, ""
	case 5, 6:
		req, _ := http.NewRequest("GET", baseURL+fmt.Sprintf("/team/get?team_name=%s", teamName), nil)
		return req, ""
	case 7, 8:
		prID := atomic.AddInt64(prIDCounter, 1)
		prIDStr := fmt.Sprintf("pr-load-%s-%d", testRunID, prID)
		userID := (int(prID) % 200) + 1
		body := map[string]interface{}{
			"pull_request_id":   prIDStr,
			"pull_request_name": fmt.Sprintf("Load Test PR %d", prID),
			"author_id":         fmt.Sprintf("u%d", userID),
		}
		bodyJSON, _ := json.Marshal(body)
		req, _ := http.NewRequest("POST", baseURL+"/pullRequest/create", bytes.NewBuffer(bodyJSON))
		req.Header.Set("Content-Type", "application/json")
		return req, prIDStr
	case 9:
		prMutex.Lock()
		var prIDStr string
		if len(*createdPRsQueue) > 0 {
			idx := len(*createdPRsQueue) - 1
			prIDStr = (*createdPRsQueue)[idx]
		}
		prMutex.Unlock()

		if prIDStr == "" {
			req, _ := http.NewRequest("GET", baseURL+"/stats", nil)
			return req, ""
		}

		body := map[string]interface{}{
			"pull_request_id": prIDStr,
		}
		bodyJSON, _ := json.Marshal(body)
		req, _ := http.NewRequest("POST", baseURL+"/pullRequest/merge", bytes.NewBuffer(bodyJSON))
		req.Header.Set("Content-Type", "application/json")
		return req, ""
	}

	req, _ := http.NewRequest("GET", baseURL+"/stats", nil)
	return req, ""
}

func sortLatencies(latencies []time.Duration) {
	sort.Slice(latencies, func(i, j int) bool {
		return latencies[i] < latencies[j]
	})
}

func percentile(latencies []time.Duration, p float64) time.Duration {
	if len(latencies) == 0 {
		return 0
	}
	index := int(float64(len(latencies)) * p / 100.0)
	if index >= len(latencies) {
		index = len(latencies) - 1
	}
	return latencies[index]
}

func (r *LoadTestResult) CalculateMetrics() {
	r.CalculatePercentiles()
}

func (r *LoadTestResult) CalculatePercentiles() {
	if len(r.Latencies) == 0 {
		return
	}
	latenciesCopy := make([]time.Duration, len(r.Latencies))
	copy(latenciesCopy, r.Latencies)
	sortLatencies(latenciesCopy)
	r.P50Latency = percentile(latenciesCopy, 50)
	r.P95Latency = percentile(latenciesCopy, 95)
	r.P99Latency = percentile(latenciesCopy, 99)
}

func (r *LoadTestResult) SuccessRate() float64 {
	if r.TotalRequests == 0 {
		return 0
	}
	return float64(r.SuccessfulRequests) / float64(r.TotalRequests) * 100
}

func (r *LoadTestResult) AverageRPS() float64 {
	if r.TotalDuration.Seconds() == 0 {
		return 0
	}
	return float64(r.TotalRequests) / r.TotalDuration.Seconds()
}
