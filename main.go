package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/cedev-1/yt-id-scraper/scraper"
)

func main() {
	// Define a flag for the URL
	urlPtr := flag.String("url", "", "The YouTube URL to scrape (video, channel, handle, etc.)")
	flag.Parse()

	// If no flag provided, check positional args
	var inputURL string
	if *urlPtr != "" {
		inputURL = *urlPtr
	} else if len(flag.Args()) > 0 {
		inputURL = flag.Args()[0]
	} else {
		fmt.Println("Usage: yt-id-scraper -url <url> OR yt-id-scraper <url>")
		os.Exit(1)
	}

	channelID, err := scraper.GetChannelID(inputURL)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(channelID)
}
