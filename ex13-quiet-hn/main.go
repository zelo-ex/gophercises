package main

import (
	"flag"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"gophercises.local/quiet-hn/hn"
)

type resultWithMutex struct {
	timestick time.Time
	stories   []item
	mutex     sync.RWMutex
}

func main() {
	// parse flags
	var port, numStories int
	flag.IntVar(&port, "port", 3000, "the port to start the web server on")
	flag.IntVar(&numStories, "num_stories", 30, "the number of top stories to display")
	flag.Parse()

	tpl := template.Must(template.ParseFiles("./index.gohtml"))
	cache := resultWithMutex{
		time.Time{},
		make([]item, numStories),
		sync.RWMutex{},
	}

	http.HandleFunc("/", handler(numStories, tpl, &cache))

	// Start the server
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", port), nil))
}

func handler(numStories int, tpl *template.Template, cache *resultWithMutex) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		limit := numStories * 5 / 4
		stories := make([]item, limit)
		cache.mutex.RLock()
		if cache.timestick.IsZero() || time.Since(cache.timestick) >= 10*time.Minute {
			cache.mutex.RUnlock()
			var client hn.Client
			ids, err := client.TopItems()
			if err != nil {
				http.Error(w, "Failed to load top stories", http.StatusInternalServerError)
				return
			}
			var wg sync.WaitGroup
			ids = ids[:limit]
			for originId, id := range ids {
				wg.Add(1)
				go func(originId, id int) {
					defer wg.Done()
					hnItem, err := client.GetItem(id)
					if err != nil {
						return
					}
					item := parseHNItem(hnItem)
					if isStoryLink(item) {
						stories[originId] = item
					}
				}(originId, id)
			}
			wg.Wait()
			cache.mutex.Lock()
			idx := 0
			for _, s := range stories {
				if s.Type != "" && idx < numStories {
					cache.stories[idx] = s
					idx++
				}
			}
			cache.timestick = time.Now()
			cache.mutex.Unlock()
		} else {
			cache.mutex.RUnlock()
		}
		cache.mutex.RLock()
		stories = append([]item(nil), cache.stories...)
		cache.mutex.RUnlock()
		data := templateData{
			Stories: stories,
			Time:    time.Since(start),
		}
		err := tpl.Execute(w, data)
		if err != nil {
			http.Error(w, "Failed to process the template", http.StatusInternalServerError)
			return
		}
	})
}

func isStoryLink(item item) bool {
	return item.Type == "story" && item.URL != ""
}

func parseHNItem(hnItem hn.Item) item {
	ret := item{Item: hnItem}
	url, err := url.Parse(ret.URL)
	if err == nil {
		ret.Host = strings.TrimPrefix(url.Hostname(), "www.")
	}
	return ret
}

// item is the same as the hn.Item, but adds the Host field
type item struct {
	hn.Item
	Host string
}

type templateData struct {
	Stories []item
	Time    time.Duration
}
