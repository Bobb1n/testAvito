package main

import (
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	var (
		targetURL    = flag.String("url", "http://localhost:8080", "Target URL")
		rps          = flag.Int("rps", 5, "Requests per second")
		duration     = flag.Duration("duration", 60*time.Second, "Test duration")
		concurrency  = flag.Int("c", 2, "Concurrency level")
		prepareData  = flag.Bool("prepare", true, "Prepare test data (20 teams, 200 users)")
		teams        = flag.Int("teams", 20, "Number of teams for test data")
		usersPerTeam = flag.Int("users-per-team", 10, "Users per team")
	)
	flag.Parse()

	if *prepareData {
		fmt.Println("Preparing test data...")
		if err := PrepareTestData(*targetURL, *teams, *usersPerTeam); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to prepare test data: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Test data prepared successfully!")

		defaultDuration := 60 * time.Second
		if *duration == defaultDuration {
			fmt.Println("Preparation only mode (default duration detected). Exiting.")
			fmt.Println("To run load test after preparation, use: go run ./tests/load -url http://localhost:8080 -rps 5 -duration 30s -prepare=false")
			os.Exit(0)
		}

		fmt.Println("Waiting 2 seconds for data to be ready...")
		time.Sleep(2 * time.Second)
	}

	config := LoadTestConfig{
		TargetURL:      *targetURL,
		RPS:            *rps,
		Duration:       *duration,
		Concurrency:    *concurrency,
		SuccessRateSLI: 99.9,
		LatencySLI:     300 * time.Millisecond,
	}

	fmt.Printf("\nStarting load test:\n")
	fmt.Printf("  URL: %s\n", config.TargetURL)
	fmt.Printf("  RPS: %d\n", config.RPS)
	fmt.Printf("  Duration: %v\n", config.Duration)
	fmt.Printf("  Concurrency: %d\n", config.Concurrency)
	fmt.Printf("  SLI Success Rate: %.1f%%\n", config.SuccessRateSLI)
	fmt.Printf("  SLI Latency: %v\n\n", config.LatencySLI)
	fmt.Println("Running load test...")

	result := RunLoadTest(config)

	fmt.Println("Load test completed, calculating metrics...")

	result.CalculateMetrics()

	report := generateReport(result, config)
	fmt.Println(report)
}

func generateReport(result *LoadTestResult, config LoadTestConfig) string {
	successRate := result.SuccessRate()
	avgRPS := result.AverageRPS()
	slisMet := successRate >= config.SuccessRateSLI && result.P99Latency <= config.LatencySLI

	report := fmt.Sprintf(`
========================================
LOAD TEST RESULTS
========================================

Total Requests:        %d
Successful:            %d
Failed:                %d
Duration:              %v

Average RPS:           %.2f (target: %d)

Latency Metrics:
  Min:                 %v
  Max:                 %v
  P50 (median):        %v
  P95:                 %v
  P99:                 %v (SLI: %v)

Success Rate:          %.2f%% (SLI: %.1f%%)

SLI Compliance:
  Success Rate:        %s
  Latency (P99):       %s
  Overall:             %s

========================================
`, result.TotalRequests,
		result.SuccessfulRequests,
		result.FailedRequests,
		result.TotalDuration,
		avgRPS, config.RPS,
		result.MinLatency,
		result.MaxLatency,
		result.P50Latency,
		result.P95Latency,
		result.P99Latency, config.LatencySLI,
		successRate, config.SuccessRateSLI,
		status(successRate >= config.SuccessRateSLI),
		status(result.P99Latency <= config.LatencySLI),
		status(slisMet))

	return report
}

func status(met bool) string {
	if met {
		return "✓ PASS"
	}
	return "✗ FAIL"
}
