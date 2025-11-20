package main

import (
	"net/url"
	"testing"

	"github.com/temoto/robotstxt"
)

type mockCrawler struct {
	Crawler
	robotsData *robotstxt.RobotsData
}

// newMockCrawler initializes a mockCrawler with a non-nil hosts map and sets robotsData for the test host
func newMockCrawler(robotsData *robotstxt.RobotsData, host string) *mockCrawler {
	mc := &mockCrawler{robotsData: robotsData}
	mc.hosts = make(map[string]*HostState)
	mc.hosts[host] = &HostState{robots: robotsData}
	return mc
}

func TestRobotsAllowed(t *testing.T) {
	robotsTxt := "User-agent: *\nDisallow: /private\nAllow: /public"
	robotsData, err := robotstxt.FromBytes([]byte(robotsTxt))
	if err != nil {
		t.Fatalf("Failed to parse robots.txt: %v", err)
	}
	host := "example.com"
	mc := newMockCrawler(robotsData, host)
	mc.UserAgent = "*"

	allowedURL, _ := url.Parse("https://example.com/public")
	if !mc.robotsAllowed(allowedURL) {
		t.Error("Expected /public to be allowed")
	}
	blockedURL, _ := url.Parse("https://example.com/private")
	if mc.robotsAllowed(blockedURL) {
		t.Error("Expected /private to be disallowed")
	}
}

// Note: fetchRobots requires a working fetch method and a real HTTP response, so we only test error propagation for nil response here.
func TestFetchRobots_Error(t *testing.T) {
	c := &Crawler{}
	u, _ := url.Parse("https://example.com")
	// Simulate error by passing nil response
	// This is a placeholder test, as fetchRobots expects a valid fetch implementation.
	_, err := c.fetchRobots(u)
	if err == nil {
		t.Error("Expected error when fetch fails")
	}
}
