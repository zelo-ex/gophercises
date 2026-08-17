package main

import (
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"runtime/debug"
	"strconv"

	"github.com/alecthomas/chroma/formatters/html"
	"github.com/alecthomas/chroma/lexers"
	"github.com/alecthomas/chroma/styles"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/debug/", sourceCodeHandler)
	mux.HandleFunc("/panic/", panicDemo)
	mux.HandleFunc("/panic-after/", panicAfterDemo)
	mux.HandleFunc("/", hello)
	log.Fatal(http.ListenAndServe(":3000", devMw(mux)))
}

func devMw(app http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Println(err)
				stack := debug.Stack()
				log.Println(string(stack))
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = fmt.Fprintf(w, "<h1>panic: %v</h1>%s", err, makeLinks(string(stack)))
			}
		}()
		app.ServeHTTP(w, r)
	}
}

func sourceCodeHandler(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Query().Get("path")
	line, err := strconv.Atoi(r.URL.Query().Get("line"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	src, err := os.ReadFile(path)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	var ranges [][2]int
	if line > 0 {
		ranges = [][2]int{{line, line}}
	}
	formatter := html.New(
		html.TabWidth(8),
		html.WithLineNumbers(true),
		html.LineNumbersInTable(true),
		html.HighlightLines(ranges),
	)
	lexer := lexers.Get("go")
	iterator, err := lexer.Tokenise(nil, string(src))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	style := styles.Get("monokai")
	if style == nil {
		style = styles.Fallback
	}
	w.Header().Set("Content-Type", "text/html;chatset=utf-8;")
	_ = formatter.Format(w, style, iterator)
}

func makeLinks(stack string) string {
	fileLineRe, err := regexp.Compile(`(\S+\.go):(\d+)`)
	if err != nil {
		return "regexp compile error."
	}
	return fileLineRe.ReplaceAllStringFunc(stack, func(match string) string {
		parts := fileLineRe.FindStringSubmatch(match)
		path, line := parts[1], parts[2]

		v := url.Values{}
		v.Set("path", path)
		v.Set("line", line)

		return fmt.Sprintf("<br><a href=\"/debug/?%s\">%s</a>",
			v.Encode(), match)
	})
}

func panicDemo(w http.ResponseWriter, r *http.Request) {
	funcThatPanics()
}

func panicAfterDemo(w http.ResponseWriter, r *http.Request) {
	_, _ = fmt.Fprint(w, "<h1>Hello!</h1>")
	funcThatPanics()
}

func funcThatPanics() {
	panic("Oh no!")
}

func hello(w http.ResponseWriter, r *http.Request) {
	_, _ = fmt.Fprintln(w, "<h1>Hello!</h1>")
}
