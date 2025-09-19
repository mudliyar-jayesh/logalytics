package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"sync"
	"time"
)

type LogEntry struct {
	IPAddress string
	TimeStamp time.Time
	Method    string
	Path      string
	Status    int
}

type Analytics struct {
	mu                sync.Mutex
	TotalRequest      int
	TotalPostRequests int
	UniqueVisitors    map[string]bool
	Error404Count     int
	PageCounts        map[string]int
	VisitorCounts     map[string]int
}

var logRegex = regexp.MustCompile(`^(\S+) \S+ \S+ \[(.+)\] "(\S+) (\S+) \S+" (\d{3}) \d+$`)

func parseLine(line string) (*LogEntry, error) {
	matches := logRegex.FindStringSubmatch(line)
	if matches == nil {
		return nil, fmt.Errorf("line does not match expected format: %s", line)
	}

	const timeLayout = "02/Jan/2006:15:04:05 -0700"
	timestamp, err := time.Parse(timeLayout, matches[2])
	if err != nil {
		return nil, fmt.Errorf("could not parse timestamp: %s", matches[2])
	}

	statusCode, err := strconv.Atoi(matches[5])
	if err != nil {
		return nil, fmt.Errorf("could not parse status code: %s", matches[5])
	}
	return &LogEntry{
		IPAddress: matches[1],
		TimeStamp: timestamp,
		Method:    matches[3],
		Path:      matches[4],
		Status:    statusCode,
	}, nil
}

func getTopK(counts map[string]int, k int) []Node {
	pq := NewMinHeap()

	for url, count := range counts {
		item := &Node{PropName: url, Count: count}
		pq.Push(item)

		if pq.Len() > k {
			pq.Pop()
		}
	}

	topK := make([]Node, pq.Len())
	for i := pq.Len() - 1; i >= 0; i-- {
		topK[i] = *pq.Pop()
	}
	return topK
}

func findErrorSpike(logEntries []*LogEntry, windowDuration time.Duration) (time.Time, int) {
	if len(logEntries) == 0 {
		return time.Time{}, 0
	}

	var maxErrors int
	var spikeTime time.Time

	currentWindowErrors := 0
	windowStartIndex := 0
	for _, entry := range logEntries {
		if entry.Status >= 500 {
			currentWindowErrors++
		}

		for entry.TimeStamp.Sub(logEntries[windowStartIndex].TimeStamp) > windowDuration {
			if logEntries[windowStartIndex].Status >= 500 {
				currentWindowErrors--
			}
			windowStartIndex++
		}

		if currentWindowErrors > maxErrors {
			maxErrors = currentWindowErrors
			spikeTime = entry.TimeStamp
		}
	}
	return spikeTime, maxErrors
}

func worker(id int, wg *sync.WaitGroup, jobs <-chan string, stats *Analytics) {
	defer wg.Done()

	for line := range jobs {
		entry, err := parseLine(line)
		if err != nil {
			log.Printf("Worker %d skipping malformed line: %v", id, err)
			continue
		}

		stats.mu.Lock()
		stats.UniqueVisitors[entry.IPAddress] = true
		if entry.Status == 404 {
			stats.Error404Count++
		}
		if entry.Method == "POST" {
			stats.TotalPostRequests++
		}
		stats.TotalRequest++
		stats.VisitorCounts[entry.IPAddress]++
		stats.PageCounts[entry.Path]++

		stats.mu.Unlock()

	}
}

func main() {
	if len(os.Args) < 2 {
		log.Fatalf("Usage: %s <log-file-path>", os.Args[0])
	}

	filePath := os.Args[1]

	const numWorkers = 10
	var wg sync.WaitGroup
	jobs := make(chan string, 100)

	stats := Analytics{
		UniqueVisitors: make(map[string]bool),
		PageCounts:     make(map[string]int),
		VisitorCounts:  make(map[string]int),
	}

	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go worker(w, &wg, jobs, &stats)
	}

	//	var allLogEntries []*LogEntry

	go func() {
		file, err := os.Open(filePath)
		if err != nil {
			log.Fatalf("Failed to open log file: %v", err)
		}
		defer file.Close()
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			jobs <- scanner.Text()
		}

		if err := scanner.Err(); err != nil {
			log.Fatalf("Error reading log file: %v", err)
		}

		close(jobs)
	}()

	wg.Wait()

	fmt.Println("--- Logalytics Report ---")
	fmt.Printf("Total requests processed: %d\n", stats.TotalRequest)
	fmt.Printf("Total Post requests: %d\n", stats.TotalPostRequests)
	fmt.Printf("Unique Visitors (IPs): %d\n", len(stats.UniqueVisitors))
	fmt.Printf("Total 404 Errors: %d\n", stats.Error404Count)
	topPages := getTopK(stats.PageCounts, 5)
	fmt.Println("\n--- Top 5 Most Requested Pages ---")
	for i, page := range topPages {
		fmt.Printf("%d. %s (%d requests)\n", i+1, page.PropName, page.Count)
	}

	topVisitors := getTopK(stats.VisitorCounts, 5)
	fmt.Println("\n--- Top 5 Visitors ---")
	for i, page := range topVisitors {
		fmt.Printf("%d. %s (%d requests)\n", i+1, page.PropName, page.Count)
	}
	/*
		spikeTime, maxErrors := findErrorSpike(allLogEntries, 60*time.Second)
		fmt.Println("\n---Server Error Spike Detection (60s Window) ---")
		if maxErrors > 0 {
			fmt.Println("Highest spike detected: %d errors, ending at %s\n", maxErrors, spikeTime.Format(time.RFC1123))
		} else {
			fmt.Println("No server errors (5xx) found")
		}
	*/

	fmt.Println("-------------------------")

}
