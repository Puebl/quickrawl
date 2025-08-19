package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"sync"
	"time"
)

var titleRe = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`) 

func fetch(url string) (string, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("status %s", resp.Status)
	}
	s := bufio.NewScanner(resp.Body)
	s.Buffer(make([]byte, 0, 64*1024), 2*1024*1024)
	var html string
	for s.Scan() { html += s.Text() }
	m := titleRe.FindStringSubmatch(html)
	if len(m) >= 2 { return m[1], nil }
	return "(no title)", nil
}

func main() {
	if len(os.Args) < 2 { fmt.Println("usage: go run main.go <url1> <url2> ..."); return }
	urls := os.Args[1:]
	jobs := make(chan string)
	wg := sync.WaitGroup{}
	workers := 8
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for u := range jobs {
				t, err := fetch(u)
				if err != nil { fmt.Printf("ERR %s: %v\n", u, err) } else { fmt.Printf("OK  %s -> %s\n", u, t) }
			}
		}()
	}
	for _, u := range urls { jobs <- u }
	close(jobs)
	wg.Wait()
}
