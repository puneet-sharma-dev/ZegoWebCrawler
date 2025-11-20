package main

import (
	"net/url"
	"strings"
	"sync"
	"testing"
)

func TestParseLinks(t *testing.T) {
	htmlContent := `<html><body><a href="/foo">Foo</a><a href="#bar">Bar</a><a href="https://example.com/bar">Bar2</a></body></html>`
	base, _ := url.Parse("https://example.com/base")
	links := parseLinks(strings.NewReader(htmlContent), base)
	if len(links) != 2 {
		t.Errorf("Expected 2 links, got %d", len(links))
	}
	if links[0].String() != "https://example.com/foo" {
		t.Errorf("Expected first link to be https://example.com/foo, got %s", links[0].String())
	}
	if links[1].String() != "https://example.com/bar" {
		t.Errorf("Expected second link to be https://example.com/bar, got %s", links[1].String())
	}
}

func TestSameHost(t *testing.T) {
	a, _ := url.Parse("https://example.com/foo")
	b, _ := url.Parse("https://example.com/bar")
	c, _ := url.Parse("https://other.com/foo")
	if !sameHost(a, b) {
		t.Error("Expected sameHost to be true for same host")
	}
	if sameHost(a, c) {
		t.Error("Expected sameHost to be false for different hosts")
	}
}

func TestGetHostState(t *testing.T) {
	crawler := &Crawler{
		hosts:   make(map[string]*HostState),
		hostsMu: sync.Mutex{},
	}
	host := "example.com"
	state := crawler.getHostState(host)
	if state == nil {
		t.Error("Expected non-nil HostState")
	}
	// Should return the same pointer for the same host
	state2 := crawler.getHostState(host)
	if state != state2 {
		t.Error("Expected same HostState for same host")
	}
}
