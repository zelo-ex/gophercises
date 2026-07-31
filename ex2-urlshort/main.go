package main

import (
	"fmt"
	"log"
	"net/http"
	"urlshort"
)

func main() {
	mux := defaultMux()

	// Build the MapHandler using the mux as the fallback
	pathsToUrls := map[string]string{
		"/urlshort-godoc": "https://godoc.org/github.com/gophercises/urlshort",
		"/yaml-godoc":     "https://godoc.org/gopkg.in/yaml.v2",
	}
	mapHandler := urlshort.MapHandler(pathsToUrls, mux)

	// yamlFile := "testdata.yaml"
	// yamlHandler, err := urlshort.YAMLHandlerFromFile(yamlFile, mapHandler)
	jsonFile := "testdata.json"
	jsonHandler, err := urlshort.JSONHandlerFromFile(jsonFile, mapHandler)
	if err != nil {
		panic(err)
	}
	fmt.Println("Starting the server on :8080")
	// err = http.ListenAndServe(":8080", yamlHandler)
	err = http.ListenAndServe(":8080", jsonHandler)
	if err != nil {
		panic(err)
	}
}

func defaultMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/", hello)
	return mux
}

func hello(w http.ResponseWriter, r *http.Request) {
	_, err := fmt.Fprintln(w, "Hello, world!")
	if err != nil {
		log.Fatal(err)
	}
}
