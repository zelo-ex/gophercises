package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"runtime/debug"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/panic/", panicDemo)
	mux.HandleFunc("/panic-after/", panicAfterDemo)
	mux.HandleFunc("/", hello)
	log.Fatal(http.ListenAndServe(":3000", recoverMw(mux)))
}

type bufferedWriter struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
	buf         []byte
	flushed     bool
}

func (b *bufferedWriter) WriteHeader(status int) {
	b.status = status
	b.wroteHeader = true
}

func (b *bufferedWriter) Write(p []byte) (int, error) {
	if !b.wroteHeader {
		b.WriteHeader(http.StatusOK)
	}
	b.buf = append(b.buf, p...)
	return len(p), nil
}

func (b *bufferedWriter) Flush() {
	if !b.flushed {
		b.ResponseWriter.WriteHeader(b.status)
		_, _ = b.ResponseWriter.Write(b.buf)
		b.flushed = true
	}
	if f, ok := b.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func recoverMw(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bw := &bufferedWriter{ResponseWriter: w, status: http.StatusOK}
		defer func() {
			if err := recover(); err != nil {
				stack := debug.Stack()
				log.Printf("panic: %v\n%s", err, stack)
				if os.Getenv("ENV") == "development" {
					w.WriteHeader(
						http.StatusInternalServerError)
					fmt.Fprintf(w,
						"panic: %v\n%s",
						err, stack)
				} else {
					http.Error(w,
						"Something went wrong",
						http.StatusInternalServerError)
				}
			} else {
				bw.Flush()
			}
		}()
		next.ServeHTTP(bw, r)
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
