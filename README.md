# Go QuickCrawl

Tiny concurrent web crawler in Go. Fetches URLs and prints page titles with a worker pool.

## Build & Run
```
cd go_quickcrawl
go run main.go https://golang.org https://example.com
```

Options: none (MVP). You can pass many URLs; it will fetch concurrently.
