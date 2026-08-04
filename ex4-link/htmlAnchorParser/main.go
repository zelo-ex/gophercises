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

func HTMLFileParsed(fileName string) (linkList []Link, err error) {
	htmlByte, err := os.ReadFile(fileName)
	if err != nil {
		return nil, err
	}
	return HTMLStringParsed(string(htmlByte))
}

func HTMLStringParsed(fileContent string) (linkList []Link, err error) {
	htmlDoc, err := html.Parse(strings.NewReader(fileContent))
	if err != nil {
		return nil, err
	}
	return HTMLStructParsed(htmlDoc), nil
}

func HTMLStructParsed(htmlDoc *html.Node) (linkList []Link) {
	for n := range htmlDoc.Descendants() {
		if n.Type == html.ElementNode && n.DataAtom == atom.A {
			linkList = append(linkList, AnchorParser(n))
		}
	}
	return
}

func AnchorParser(anchor *html.Node) (link Link) {
	link = Link{}
	for _, a := range anchor.Attr {
		if a.Key == "href" {
			link.Href = a.Val
			break
		}
	}
	for c := range anchor.Descendants() {
		if c.Type == html.TextNode {
			text := strings.TrimSpace(c.Data)
			if text != "" {
				link.Text += text
			}
		}
	}
	return
}

func (link Link) String() string {
	return fmt.Sprintf("{Href: \"%s\", Text: \"%s\"}", link.Href, link.Text)
}
