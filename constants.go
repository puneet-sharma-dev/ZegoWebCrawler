package main

import (
	"context"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/temoto/robotstxt"
)

// Job is a URL to crawl
type Job struct {
	URL *url.URL
}

// HostState keeps robots rules and last request time for politeness
type HostState struct {
	robots *robotstxt.RobotsData
	mu     sync.Mutex
	last   time.Time
}

// Crawler configuration and state
type Crawler struct {
	UserAgent  string
	Workers    int
	Delay      time.Duration
	Queue      chan Job
	Visited    map[string]struct{}
	visitedMu  sync.Mutex
	counterMu  sync.Mutex
	counter    int
	hosts      map[string]*HostState
	hostsMu    sync.Mutex
	httpClient *http.Client
	wg         sync.WaitGroup
	ctx        context.Context
	cancel     context.CancelFunc
}
