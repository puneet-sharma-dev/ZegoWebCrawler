package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

func NewCrawler(userAgent string, workers int, delay time.Duration) *Crawler {
	ctx, cancel := context.WithCancel(context.Background())
	return &Crawler{
		UserAgent:  userAgent,
		Workers:    workers,
		Delay:      delay,
		Queue:      make(chan Job, 10000),
		Visited:    make(map[string]struct{}),
		visitedMu:  sync.Mutex{},
		counter:    0,
		counterMu:  sync.Mutex{},
		hosts:      make(map[string]*HostState),
		httpClient: &http.Client{Timeout: 15 * time.Second},
		ctx:        ctx,
		cancel:     cancel,
	}
}

func main() {
	seed := flag.String("seed", "https://example.com", "seed url")
	workers := flag.Int("workers", 10, "number of worker goroutines")
	delay := flag.Duration("delay", 2*time.Millisecond, "per-host politeness delay")
	userAgent := flag.String("ua", "GoCrawler/1.0 (+https://example.com)", "User-Agent")
	flag.Parse()

	c := NewCrawler(*userAgent, *workers, *delay)
	go func() {
		defer c.Stop()
		for {
			c.counterMu.Lock()
			cval := c.counter
			c.counterMu.Unlock()

			if cval == 0 {
				time.Sleep(30 * time.Second)
				c.counterMu.Lock()
				if c.counter > 0 {
					c.counterMu.Unlock()
					continue
				}
				c.counterMu.Unlock()
				break
			}
			time.Sleep(5 * time.Second)
		}
	}()

	if err := c.Start(*seed); err != nil {
		log.Fatalf("crawler failed: %v", err)
	}

	fmt.Println("Crawl finished")
	fmt.Printf("Total URLs Visited %+v", len(c.Visited))
}
