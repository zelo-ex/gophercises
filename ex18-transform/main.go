package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"maps"
	"mime/multipart"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

type filelist struct {
	list  map[string]time.Time
	mutex sync.Mutex
}

func errHandler(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	// cmd := exec.Command("primitive",
	// 	"-i", "cover.png",
	// 	"-o", "cover.out.png",
	// 	"-m", "1",
	// 	"-n", "100",
	// )
	// err := cmd.Run()
	// if err != nil {
	// 	log.Fatal(err)
	// }

	var port int
	flag.IntVar(&port, "port", 54235, "the port to start the web server on")
	flag.Parse()

	var fl filelist
	fl.mutex.Lock()
	fl.list = make(map[string]time.Time)
	fl.mutex.Unlock()
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		for range ticker.C {
			now := time.Now()
			fl.mutex.Lock()
			for path, expire := range fl.list {
				if now.After(expire) {
					err := os.Remove(path)
					if err != nil {
						log.Println("Remove failed:", err)
						continue
					}
					delete(fl.list, path)
				}
			}
			fl.mutex.Unlock()
		}
	}()
	http.HandleFunc("/", indexHandler())
	http.HandleFunc("/upload", fileHandler(&fl))
	http.HandleFunc("/choose", chooseHandler(&fl))
	http.HandleFunc("/static", staticHandler())
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", port), nil))
}

func indexHandler() http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		html := `<form action="/upload" method="post" enctype="multipart/form-data">
			<input type="file" name="image" />
			<input type="submit" value="upload" />
		</form>`
		w.Header().Set("Content-Type", "text/html;chatset=utf-8;")
		_, err := fmt.Fprint(w, html)
		errHandler(err)
	})
}

func saveTmpFile(file multipart.File) string {
	handlerFile, err := os.CreateTemp("", "upload-*.png")
	defer func() {
		err = handlerFile.Close()
		errHandler(err)
	}()
	errHandler(err)
	_, err = io.Copy(handlerFile, file)
	errHandler(err)
	log.Println("Upload Success:", handlerFile.Name())
	return handlerFile.Name()
}

func fileHandler(fl *filelist) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _, err := r.FormFile("image")
		errHandler(err)
		defer func() {
			err = data.Close()
			errHandler(err)
		}()

		path := saveTmpFile(data)
		fl.mutex.Lock()
		fl.list[path] = time.Now()
		fl.mutex.Unlock()

		http.Redirect(w, r, "/choose?image="+path, http.StatusFound)
	})
}

func chooseHandler(fl *filelist) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		urlQuery := r.URL.Query()
		image, mode, n := urlQuery.Get("image"), urlQuery.Get("mode"), urlQuery.Get("n")
		sb := strings.Builder{}
		var localFl filelist
		fl.mutex.Lock()
		localFl.mutex.Lock()
		localFl.list = make(map[string]time.Time)
		maps.Copy(localFl.list, fl.list)
		localFl.mutex.Unlock()
		fl.mutex.Unlock()
		switch {
		case mode == "":
			var wg sync.WaitGroup
			for _, m := range []int{1, 2, 3, 4} {
				wg.Go(func() {
					output := transform(image, m, 100)

					localFl.mutex.Lock()
					localFl.list[output] = time.Now()
					localFl.mutex.Unlock()

					_, _ = fmt.Fprintf(&sb,
						`<a href="/choose?image=%s&mode=%d">
						<image width="300" src="%s" />
					</a>`,
						output, m,
						fmt.Sprintf("/static?image=%s", output),
					)
				})
			}
			wg.Wait()
		case n == "":
			var wg sync.WaitGroup
			for _, num := range []int{50, 100, 150, 200} {
				wg.Go(func() {
					output := transform(image, func() int {
						res, _ := strconv.Atoi(mode)
						return res
					}(), num)

					fl.mutex.Lock()
					fl.list[output] = time.Now()
					fl.mutex.Unlock()

					_, _ = fmt.Fprintf(&sb,
						`<a href="/choose?image=%s&mode=%s&n=%d">
						<image width="300" src="%s" />
					</a>`,
						output, mode, num,
						fmt.Sprintf("/static?image=%s", output),
					)
				})
			}
		default:
			output := transform(image, func() int {
				res, _ := strconv.Atoi(mode)
				return res
			}(), func() int {
				res, _ := strconv.Atoi(n)
				return res
			}())

			localFl.mutex.Lock()
			localFl.list[output] = time.Now()
			localFl.mutex.Unlock()

			_, _ = fmt.Fprintf(&sb,
				`<a href="%s"><image width="300" src="%s" /></a>`,
				fmt.Sprintf("/static?image=%s", output),
				fmt.Sprintf("/static?image=%s", output),
			)
		}
		fl.mutex.Lock()
		localFl.mutex.Lock()
		maps.Copy(fl.list, localFl.list)
		localFl.mutex.Unlock()
		fl.mutex.Unlock()
		w.Header().Set("Content-Type", "text/html;chatset=utf-8;")
		_, err := w.Write([]byte(sb.String()))
		errHandler(err)
	})
}

func staticHandler() http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		urlQuery := r.URL.Query()
		image := urlQuery.Get("image")
		if image != "" {
			http.ServeFile(w, r, image)
		}
	})
}

func transform(input string, mode, n int) string {
	output := fmt.Sprintf("%s-m%d-n%d.png", strings.TrimSuffix(input, ".png"), mode, n)
	fmt.Println(output)
	cmd := exec.Command("primitive",
		"-i", input,
		"-o", output,
		"-m", strconv.Itoa(mode),
		"-n", strconv.Itoa(n),
	)
	fmt.Println(cmd.String())
	if err := cmd.Run(); err != nil {
		log.Println("Transform failed:", err)
		return ""
	}
	return output
}
