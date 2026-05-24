package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
)

const URL = "https://learnwebscraping.dev/practice/ecommerce/"

func main() {
	if len(os.Args) < 4 {
		fmt.Println("not enough arguments provided")
		log.Fatal("usage: crawler <baseURL> <maxConcurrency> <maxPages>")
	}
	if len(os.Args) > 4 {
		log.Fatal("too many arguments provided")
	}

	rawBaseURL := os.Args[1]

	maxConcurrency, err := strconv.Atoi(os.Args[2])
	if err != nil {
		log.Fatalf("error converting maxConcurrency to int: %v", err)
	}
	maxPages, err := strconv.Atoi(os.Args[3])
	if err != nil {
		log.Fatalf("error converting maxPages to int: %v", err)
	}
	cfg, err := configure(rawBaseURL, maxConcurrency, maxPages)
	if err != nil {
		fmt.Printf("Error - configure: %v", err)
		return
	}

	fmt.Println("starting crawl of:", rawBaseURL)

	cfg.wg.Add(1)
	go cfg.crawlPage(rawBaseURL)
	cfg.wg.Wait()

	for normalizedURL := range cfg.pages {
		fmt.Printf("found: %s\n", normalizedURL)
	}

	fmt.Println("Writing JSON report...")
	err = writeJSONReport(cfg.pages, "report.json")
	if err != nil {
		log.Fatal("error writing JSON report", err)
	}
}
