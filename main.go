package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	recursive := flag.Bool("recursive", false, "crawl URLs recursively")
	includeExt := flag.Bool("external", false, "send requests to external urls")
	allUrls := flag.Bool("all", false, "include links from other html tags")
	flag.Parse()

	if flag.NArg() < 1 {
		fmt.Println("Usage: gospider [--recursive] [--external] <url>")
		os.Exit(1)
	}

	startUrl := flag.Arg(0)

	c, err := NewCrawler(startUrl, *includeExt, *recursive, *allUrls)

	if err != nil {
		fmt.Println("Error: ", err.Error())
		os.Exit(1)
	}

	c.Start()
}
