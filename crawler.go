package main

import (
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func (c *Crawler) Start(seed string) error {
	u, err := url.Parse(seed)
	if err != nil {
		return err
	}

	// push seed
	c.enqueue(Job{URL: u})

	// start workers
	for i := 0; i < c.Workers; i++ {
		c.wg.Add(1)
		go c.worker(i)
	}

	c.wg.Wait()
	return nil
}

func (c *Crawler) Stop() {
	c.cancel()
}

func (c *Crawler) enqueue(job Job) {
	key := job.URL.String()
	c.visitedMu.Lock()
	if _, ok := c.Visited[key]; ok {
		c.visitedMu.Unlock()
		return
	}
	c.Visited[key] = struct{}{}
	c.visitedMu.Unlock()

	c.counterMu.Lock()
	c.counter++
	c.counterMu.Unlock()

	select {
	case c.Queue <- job:
	default:
		c.Queue <- job
	}
}

func (c *Crawler) worker(id int) {
	defer c.wg.Done()
	for {
		select {
		case <-c.ctx.Done():
			return
		case job := <-c.Queue:
			c.process(job)
		}
	}
}

func (c *Crawler) process(job Job) {
	c.counterMu.Lock()
	c.counter--
	c.counterMu.Unlock()

	host := job.URL.Hostname()

	// check robots
	if !c.robotsAllowed(job.URL) {
		log.Printf("[%s] blocked by robots: %s", host, job.URL)
		return
	}

	// politeness per host
	c.ensurePoliteness(host)

	// fetch URL
	resp, err := c.fetch(job.URL)
	if err != nil {
		log.Printf("fetch error %s: %v", job.URL, err)
		return
	}
	defer resp.Body.Close()
	fmt.Println(job.URL)

	// parse links if html
	ct := resp.Header.Get("Content-Type")
	if strings.Contains(ct, "text/html") {
		links := parseLinks(resp.Body, job.URL)
		for _, l := range links {
			if l.Scheme != "http" && l.Scheme != "https" && l.Scheme != "" {
				continue
			}
			if l.Scheme == "" {
				l.Scheme = job.URL.Scheme
			}
			if l.Host == "" {
				l.Host = job.URL.Host
			}
			if !sameHost(job.URL, l) {
				continue
			}
			lower := strings.ToLower(l.Path)
			if strings.HasSuffix(lower, ".png") || strings.HasSuffix(lower, ".jpg") || strings.HasSuffix(lower, ".jpeg") || strings.HasSuffix(lower, ".gif") || strings.HasSuffix(lower, ".svg") || strings.HasSuffix(lower, ".pdf") || strings.HasSuffix(lower, ".zip") || strings.HasSuffix(lower, ".css") || strings.HasSuffix(lower, ".js") {
				continue
			}
			c.enqueue(Job{URL: l})
		}
	}
}

func (c *Crawler) fetch(u *url.URL) (*http.Response, error) {
	req, err := http.NewRequestWithContext(c.ctx, "GET", u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.UserAgent)
	return c.httpClient.Do(req)
}

func (c *Crawler) ensurePoliteness(host string) {
	state := c.getHostState(host)
	state.mu.Lock()
	defer state.mu.Unlock()
	if state.last.IsZero() {
		state.last = time.Now()
		return
	}
	elapsed := time.Since(state.last)
	if elapsed < c.Delay {
		wait := c.Delay - elapsed
		state.mu.Unlock()
		select {
		case <-time.After(wait):
		case <-c.ctx.Done():
		}
		state.mu.Lock()
	}
	state.last = time.Now()
}
