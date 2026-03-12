package main

import (
	"encoding/csv"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type RSS struct {
	Channel Channel `xml:"channel"`
}

type Channel struct {
	Title string `xml:"title"`
	Link  string `xml:"link"`
	Items []Item `xml:"item"`
}

type Item struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
	GUID        string `xml:"guid"`
}

func fetchRSS(url string) (*RSS, error) {
	client := &http.Client{Timeout: 20 * time.Second}

	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch RSS: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected HTTP status: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var rss RSS
	if err := xml.Unmarshal(body, &rss); err != nil {
		return nil, fmt.Errorf("failed to parse RSS XML: %w", err)
	}

	return &rss, nil
}

func cleanText(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.Join(strings.Fields(s), " ")
	return s
}

func writeCSV(rss *RSS) error {
	writer := csv.NewWriter(os.Stdout)
	defer writer.Flush()
	// Header
	if err := writer.Write([]string{
		"channel_title",
		"channel_link",
		"item_title",
		"item_link",
		"item_description",
		"item_pub_date",
		"item_guid",
	}); err != nil {
		return fmt.Errorf("failed to write CSV header: %w", err)
	}

	for _, item := range rss.Channel.Items {
		record := []string{
			cleanText(rss.Channel.Title),
			cleanText(rss.Channel.Link),
			cleanText(item.Title),
			cleanText(item.Link),
			cleanText(item.Description),
			cleanText(item.PubDate),
			cleanText(item.GUID),
		}

		if err := writer.Write(record); err != nil {
			return fmt.Errorf("failed to write CSV record: %w", err)
		}
	}

	return nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: rssread <rss_url> to stdout")
		os.Exit(1)
	}

	rssURL := os.Args[1]


	rss, err := fetchRSS(rssURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if err := writeCSV(rss); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

}
