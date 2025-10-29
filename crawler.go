package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"

	"golang.org/x/net/html"
)

type Crawler struct {
	base       *url.URL
	includeExt bool
	recursive  bool
	allUrls    bool
	depth      int
	visited    map[string]bool
	mu         sync.Mutex
	queue      chan string
	wg         sync.WaitGroup
}

func NewCrawler(startUrl string, includeExt bool, recursive bool, allUrls bool) (*Crawler, error) {
	u, err := url.Parse(startUrl)
	if err != nil {
		fmt.Println("Error parsing url: ", err)
		return nil, err
	}
	c := &Crawler{
		base:       u,
		includeExt: includeExt,
		recursive:  recursive,
		allUrls:    allUrls,
		depth:      0,
		visited:    make(map[string]bool),
		queue:      make(chan string, 100),
	}

	return c, nil
}

func (c *Crawler) Start() {
	c.wg.Add(1)
	go c.crawl(c.base.String())
	c.wg.Wait()
}

func (c *Crawler) crawl(u string) {
	defer c.wg.Done()

	if !c.markVisited(u) {
		return
	}

	resp, err := fetchUrl(u)
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}

	doc, err := parseHTML(resp.Body)
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}
	defer resp.Body.Close()

	fmt.Println(u, resp.StatusCode)

	if c.inScope(u) {
		rawLinks := c.extractLinks(doc)
		links := cleanupLinks(c.base, rawLinks, c.includeExt)

		if c.recursive || c.depth == 0 {
			c.depth += 1
			for _, l := range links {
				c.wg.Add(1)
				go c.crawl(l)
			}
		}
	}
}

func (c *Crawler) inScope(u string) bool {
	link, err := url.Parse(u)
	if err != nil {
		return false
	}

	return link.Host == c.base.Host
}

func fetchUrl(u string) (*http.Response, error) {
	client := http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Get(u)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

func parseHTML(r io.Reader) (*html.Node, error) {
	doc, err := html.Parse(r)
	if err != nil {
		return nil, err
	}
	return doc, nil
}

func (c *Crawler) markVisited(u string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.visited[u] {
		return false
	}

	c.visited[u] = true
	return true
}

func (c *Crawler) extractLinks(n *html.Node) []string {
	var results []string

	if n.Type != html.ElementNode {
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			results = append(results, c.extractLinks(child)...)
		}
		return results
	}

	results = append(results, c.extractFromNode(n)...)

	for child := n.FirstChild; child != nil; child = child.NextSibling {
		results = append(results, c.extractLinks(child)...)
	}

	return results
}

func (c *Crawler) extractFromNode(n *html.Node) []string {
	tagAttrs := map[string]string{
		"a":      "href",
		"link":   "href",
		"script": "src",
		"img":    "src",
	}

	var urls []string

	for tag, attr := range tagAttrs {
		if n.Data == tag {
			if tag == "a" || c.allUrls {
				for _, a := range n.Attr {
					if a.Key == attr {
						urls = append(urls, a.Val)
					}
				}
			}
			break
		}
	}

	return urls
}

func cleanupLinks(base *url.URL, rawLinks []string, includeExt bool) []string {
	var links []string
	for _, l := range rawLinks {
		rel, err := url.Parse(l)
		if err != nil {
			continue
		}

		abs := base.ResolveReference(rel)
		if abs.Scheme != "http" && abs.Scheme != "https" {
			continue
		}

		if includeExt || abs.Host == base.Host {
			links = append(links, abs.String())
		}
	}
	return links
}
