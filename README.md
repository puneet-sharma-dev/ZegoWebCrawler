# WebCrawler

## Overview
WebCrawler is a simple, concurrent web crawler written in Go. It is designed to efficiently crawl websites while respecting robots.txt rules and applying per-host politeness delays. The crawler uses multiple goroutines for parallel crawling and only prints successfully crawled URLs to the terminal.

## Features
- Concurrent crawling with configurable worker count
- Respects robots.txt using [github.com/temoto/robotstxt](https://github.com/temoto/robotstxt)
- Per-host politeness delay to avoid overloading servers
- Only crawls URLs on the same host as the seed
- Skips non-HTML resources (images, CSS, JS, etc.)
- Prints visited URLs to the terminal

## Usage
1. **Install Go (>= 1.24.2)**
2. **Clone the repository**
3. **Install dependencies:**
	```bash
	go mod tidy
	```
4. **Run the crawler:**
	```bash
	go run main.go -seed="https://example.com" -workers=10"
	```
	- `-seed`: Seed URL to start crawling
	- `-workers`: Number of concurrent worker goroutines
	- `-delay`: Per-host politeness delay (e.g., 2ms)
	- `-ua`: User-Agent string

## Dependencies
- [github.com/temoto/robotstxt](https://github.com/temoto/robotstxt)
- [golang.org/x/net/html](https://pkg.go.dev/golang.org/x/net/html)

## Project Structure
- `main.go`: Main crawler logic and entry point
- `robots.go`: Robots.txt handling
- `webhelper.go`: HTML link parsing and helper functions

## Author
- Puneet Sharma

## License
This project is licensed under the MIT License.
# WebCrawler
