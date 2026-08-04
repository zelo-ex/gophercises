package main

import (
	"container/list"
	"encoding/xml"
	"flag"
	"fmt"
	"htmlAnchorParser"
	"io"
	"log"
	"net/http"
	"net/url"
)

const maxDepth int = 4

type UrlStruct struct {
	Loc string `xml:"loc"`
}

type UrlsetStruct struct {
	Xmlns string      `xml:"xmlns,attr"`
	Url   []UrlStruct `xml:"url"`
}

type urlset UrlsetStruct

func getAnchorAndParsed(link string) (list []htmlAnchorParser.Link, err error) {
	linkUrl, err := url.Parse(link)
	if err != nil {
		return nil, err
	}
	if linkUrl.Scheme == "" {
		linkUrl.Scheme = "https"
	}
	res, err := http.Get(linkUrl.String())
	if err != nil {
		return nil, err
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	list, err = htmlAnchorParser.HTMLStringParsed(string(body))
	if err != nil {
		return nil, err
	}
	return
}

func bfsSearchLink(link string, depth int) (xmlResult string, err error) {
	if depth < 0 {
		depth = maxDepth
	}
	nextQueue, nowQueue := list.New(), list.New()
	urlArray := []UrlStruct{}
	nowQueue.PushBack(link)
	for nowDepth := 0; nowDepth < depth && nowDepth < maxDepth; nowDepth++ {
		for nowQueue.Front() != nil {
			nowElem := nowQueue.Front()
			nowUrl, err := url.Parse(nowElem.Value.(string))
			if err != nil {
				return "", err
			}
			if nowUrl.Scheme != "http" && nowUrl.Scheme != "https" {
				nowQueue.Remove(nowElem)
				continue
			}
			fmt.Println(nowUrl.String())
			list, err := getAnchorAndParsed(nowUrl.String())
			if err != nil {
				return "", err
			}
			for _, val := range list {
				valUrl, err := nowUrl.Parse(val.Href)
				if err != nil {
					return "", err
				}
				nextQueue.PushBack(valUrl.String())
			}
			urlArray = append(urlArray, UrlStruct{
				Loc: nowUrl.String(),
			})
			nowQueue.Remove(nowElem)
		}
		for nextQueue.Front() != nil {
			nowQueue.PushBack(nextQueue.Front().Value)
			nextQueue.Remove(nextQueue.Front())
		}
	}
	for nowQueue.Front() != nil {
		nowQueue.Remove(nowQueue.Front())
	}
	urlset := &urlset{
		Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9",
		Url:   urlArray,
	}
	xmlBytes, err := xml.MarshalIndent(urlset, "", "  ")
	if err != nil {
		return "", err
	}
	return "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n" + string(xmlBytes), nil
}

func main() {
	link := flag.String("domain", "", "website domain")
	depth := flag.Int("depth", -1, "parse depth")
	flag.Parse()
	xml, err := bfsSearchLink(*link, *depth)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(xml)
}
