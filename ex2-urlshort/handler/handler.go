package urlshort

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"

	"gopkg.in/yaml.v2"
)

type WebsiteRedirector struct {
	Path string `yaml:"path" json:"path"`
	Url  string `yaml:"url" json:"url"`
}

// HTTP Handler made by type map
func buildMap(wr []WebsiteRedirector) (mp map[string]string) {
	mp = make(map[string]string)
	for _, value := range wr {
		mp[value.Path] = value.Url
	}
	return mp
}

func MapHandler(pathsToUrls map[string]string, fallback http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		addr, isExist := pathsToUrls[r.URL.Path]
		if isExist {
			http.Redirect(w, r, addr,
				http.StatusMovedPermanently)
		} else {
			fallback.ServeHTTP(w, r)
		}
	}
}

// YAML Parser
func parsedYAML(yml []byte) (wr []WebsiteRedirector, err error) {
	reader := strings.NewReader(string(yml))
	decoder := yaml.NewDecoder(reader)
	err = decoder.Decode(&wr)
	if err != nil {
		log.Fatal(err)
		return []WebsiteRedirector{}, err
	}
	return wr, nil
}

func YAMLHandler(yml []byte, fallback http.Handler) (http.HandlerFunc, error) {
	parsedYaml, err := parsedYAML(yml)
	if err != nil {
		return nil, err
	}
	pathMap := buildMap(parsedYaml)
	return MapHandler(pathMap, fallback), nil
}

func YAMLHandlerFromFile(ymlFile string, fallback http.Handler) (http.HandlerFunc, error) {
	yml, err := os.ReadFile(ymlFile)
	if err != nil {
		return nil, err
	}
	handler, err := YAMLHandler(yml, fallback)
	if err != nil {
		return nil, err
	}
	return handler, nil
}

// JSON Parser
func parsedJSON(jsonData []byte) (wr []WebsiteRedirector, err error) {
	reader := strings.NewReader(string(jsonData))
	decoder := json.NewDecoder(reader)
	err = decoder.Decode(&wr)
	if err != nil {
		log.Fatal(err)
		return []WebsiteRedirector{}, err
	}
	return wr, nil
}

func JSONHandler(jsonData []byte, fallback http.Handler) (http.HandlerFunc, error) {
	parsedJson, err := parsedYAML(jsonData)
	if err != nil {
		return nil, err
	}
	pathMap := buildMap(parsedJson)
	return MapHandler(pathMap, fallback), nil
}

func JSONHandlerFromFile(jsonFile string, fallback http.Handler) (http.HandlerFunc, error) {
	jsonData, err := os.ReadFile(jsonFile)
	if err != nil {
		return nil, err
	}
	handler, err := JSONHandler([]byte(jsonData), fallback)
	if err != nil {
		return nil, err
	}
	return handler, nil
}
