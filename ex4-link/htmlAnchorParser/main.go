package htmlAnchorParser

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

type Link struct {
	Href string
	Text string
}

func HTMLFileParsed(filename string) (linkList []Link, err error) {
	htmlByte, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	htmlDoc, err := html.Parse(strings.NewReader(string(htmlByte)))
	if err != nil {
		return nil, err
	}
	return HTMLStructParsed(htmlDoc), nil
}

func HTMLStructParsed(htmlDoc *html.Node) (linkList []Link) {
	for n := range htmlDoc.Descendants() {
		if n.Type == html.ElementNode && n.DataAtom == atom.A {
			link := Link{}
			for _, a := range n.Attr {
				if a.Key == "href" {
					link.Href = a.Val
					break
				}
			}
			for c := range n.Descendants() {
				if c.Type == html.TextNode {
					text := strings.TrimSpace(c.Data)
					if text != "" {
						link.Text += text
					}
				}
			}
			linkList = append(linkList, link)
		}
	}
	return
}

func (link Link) String() string {
	return fmt.Sprintf("{Href: \"%s\", Text: \"%s\"}", link.Href, link.Text)
}
