package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/temoto/robotstxt"
)

func (c *Crawler) robotsAllowed(u *url.URL) bool {
	host := u.Host
	state := c.getHostState(host)
	state.mu.Lock()
	robots := state.robots
	state.mu.Unlock()
	if robots == nil {
		r, err := c.fetchRobots(u)
		if err != nil {
			return true
		}
		state.mu.Lock()
		state.robots = r
		robots = r
		state.mu.Unlock()
	}
	if robots == nil {
		return true
	}
	group := robots.FindGroup(c.UserAgent)
	return group.Test(u.Path)
}

func (c *Crawler) fetchRobots(u *url.URL) (*robotstxt.RobotsData, error) {
	rUrl := &url.URL{Scheme: u.Scheme, Host: u.Host, Path: "/robots.txt"}
	resp, err := c.fetch(rUrl)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("robots.txt returned %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	r, err := robotstxt.FromBytes(body)
	if err != nil {
		return nil, err
	}
	return r, nil
}
