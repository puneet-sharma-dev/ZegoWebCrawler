package main

import (
	"io"
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

func parseLinks(r io.Reader, base *url.URL) []*url.URL {
	var links []*url.URL
	doc, err := html.Parse(r)
	if err != nil {
		return links
	}
	var f func(*html.Node)
	f = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "a" {
			for _, attr := range n.Attr {
				if attr.Key == "href" {
					href := strings.TrimSpace(attr.Val)
					if href == "" || strings.HasPrefix(href, "#") {
						continue
					}
					parsed, err := url.Parse(href)
					if err != nil {
						continue
					}
					resolved := base.ResolveReference(parsed)
					links = append(links, resolved)
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			f(c)
		}
	}
	f(doc)
	return links
}

func sameHost(a, b *url.URL) bool {
	return strings.EqualFold(a.Host, b.Host)
}

func (c *Crawler) getHostState(host string) *HostState {
	c.hostsMu.Lock()
	defer c.hostsMu.Unlock()
	s, ok := c.hosts[host]
	if !ok {
		s = &HostState{}
		c.hosts[host] = s
	}
	return s
}
