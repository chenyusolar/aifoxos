package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
)

func main() {
	query := url.QueryEscape("ethereum price")

	// No filter
	getResults("No Filter", "https://html.duckduckgo.com/html/?q="+query)

	// Day filter
	getResults("Day Filter", "https://html.duckduckgo.com/html/?q="+query+"&df=d")
}

func getResults(name, targetURL string) {
	fmt.Printf("\n--- %s ---\n", name)
	req, _ := http.NewRequest("GET", targetURL, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

	client := &http.Client{}
	resp, _ := client.Do(req)
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	html := string(body)
	re := regexp.MustCompile(`(?s)<a[^>]*class="[^"]*result__a[^"]*"[^>]*>(.*?)</a>`)
	matches := re.FindAllStringSubmatch(html, 3)

	tagRegex := regexp.MustCompile(`<.*?>`)
	for i, m := range matches {
		title := tagRegex.ReplaceAllString(m[1], "")
		fmt.Printf("Result %d: %s\n", i+1, title)
	}
}
