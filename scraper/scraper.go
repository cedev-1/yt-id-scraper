package scraper

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

func GetChannelID(urlStr string) (string, error) {
	if strings.Contains(urlStr, "/channel/") {
		re := regexp.MustCompile(`/channel/(UC[\w-]+)`)
		matches := re.FindStringSubmatch(urlStr)
		if len(matches) > 1 {
			return matches[1], nil
		}
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	req, err := http.NewRequest("GET", urlStr, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %v", err)
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to fetch URL: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("received non-200 status code: %d", resp.StatusCode)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %v", err)
	}
	
	return ExtractIDFromHTML(string(bodyBytes))
}

func ExtractIDFromHTML(body string) (string, error) {
	metaRegex := regexp.MustCompile(`<meta\s+itemprop="channelId"\s+content="(UC[\w-]+)"`)
	matches := metaRegex.FindStringSubmatch(body)
	if len(matches) > 1 {
		return matches[1], nil
	}

	jsonRegex := regexp.MustCompile(`"channelId":"(UC[\w-]+)"`)
	matches = jsonRegex.FindStringSubmatch(body)
    if len(matches) > 1 {
        return matches[1], nil
    }
    
    canonicalRegex := regexp.MustCompile(`<link\s+rel="canonical"\s+href="https://www\.youtube\.com/channel/(UC[\w-]+)"`)
    matches = canonicalRegex.FindStringSubmatch(body)
    if len(matches) > 1 {
        return matches[1], nil
    }

	return "", fmt.Errorf("channel ID not found in page content")
}
