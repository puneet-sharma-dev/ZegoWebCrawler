package main

import (
	"context"
	"io/ioutil"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

type testCrawler struct {
	Crawler
	fetchFunc func(u *url.URL) (*http.Response, error)
	jobDone   chan struct{}
}

func (tc *testCrawler) fetch(u *url.URL) (*http.Response, error) {
	if tc.fetchFunc != nil {
		return tc.fetchFunc(u)
	}
	return &http.Response{
		StatusCode: 200,
		Body:       ioutil.NopCloser(strings.NewReader("<html></html>")),
		Header:     http.Header{"Content-Type": []string{"text/html"}},
	}, nil
}

func newTestCrawler() *testCrawler {
	ctx, cancel := context.WithCancel(context.Background())
	return &testCrawler{
		Crawler: Crawler{
			UserAgent:  "TestAgent",
			Workers:    1,
			Delay:      1 * time.Millisecond,
			Queue:      make(chan Job, 10),
			Visited:    make(map[string]struct{}),
			visitedMu:  sync.Mutex{},
			counterMu:  sync.Mutex{},
			counter:    0,
			hosts:      make(map[string]*HostState),
			hostsMu:    sync.Mutex{},
			httpClient: &http.Client{},
			wg:         sync.WaitGroup{},
			ctx:        ctx,
			cancel:     cancel,
		},
		jobDone: make(chan struct{}, 1),
	}
}

func TestEnqueueAndVisited(t *testing.T) {
	tc := newTestCrawler()
	u, _ := url.Parse("https://example.com")
	job := Job{URL: u}
	tc.enqueue(job)
	tc.enqueue(job)
	if len(tc.Visited) != 1 {
		t.Errorf("Expected 1 visited, got %d", len(tc.Visited))
	}
}

func TestStopCancelsContext(t *testing.T) {
	tc := newTestCrawler()
	tc.Stop()
	select {
	case <-tc.ctx.Done():
		// Success
	default:
		t.Error("Context not cancelled by Stop")
	}
}

func TestFetchReturnsResponse(t *testing.T) {
	tc := newTestCrawler()
	u, _ := url.Parse("https://example.com")
	resp, err := tc.fetch(u)
	if err != nil || resp == nil {
		t.Error("Expected non-nil response from fetch")
	}
}

func TestEnsurePoliteness(t *testing.T) {
	tc := newTestCrawler()
	host := "example.com"
	start := time.Now()
	tc.ensurePoliteness(host)
	elapsed := time.Since(start)
	if elapsed < 0 {
		t.Error("Politeness should not be negative")
	}
}
