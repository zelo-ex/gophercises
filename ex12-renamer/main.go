package main

import (
	"flag"
	"fmt"
	"log"

	"gophercises.local/renamer"
)

func main() {
	path := flag.String("path", "./", "path")
	flag.Parse()
	status, err := renamer.FileRecusion(*path)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(status)
}
