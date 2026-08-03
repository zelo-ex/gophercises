package main

import (
	"flag"
	"fmt"
	"log"

	"htmlAnchorParser"
)

func main() {
	htmlFile := flag.String("html", "", "html file you want to import")
	flag.Parse()
	linkList, err := htmlAnchorParser.HTMLFileParsed(*htmlFile)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(linkList)
}
