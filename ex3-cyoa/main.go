package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

type Option struct {
	Text string `json:"text"`
	Arc  string `json:"arc"`
}

type StoryBlock struct {
	Title   string   `json:"title"`
	Story   []string `json:"story"`
	Options []Option `json:"options"`
}

func JSONParser(jsonFile string) (jsonData map[string]StoryBlock, err error) {
	jsonByte, err := os.ReadFile(jsonFile)
	if err != nil {
		return nil, err
	}
	jsonDecoder := json.NewDecoder(strings.NewReader(string(jsonByte)))
	jsonData = make(map[string]StoryBlock)
	for {
		if err = jsonDecoder.Decode(&jsonData); err == io.EOF {
			return jsonData, nil
		} else if err != nil {
			log.Fatal(err)
		}
	}
}

func HTMLGenerator(jsonData map[string]StoryBlock, entry string) (html string, err error) {
	const htmlTemplate = `
<!DOCTYPE html>
<html>
    <head>
        <meta charset="utf-8">
        <title>Choose Your Own Adventure</title>
    </head>
    <body>
        <section class="page">
            <h1>{{.Title}}</h1>
            {{range .Story}}<p>{{.}}</p>
            {{else}}{{end}}
            <ul>
                {{range .Options}}<li><a href="/cyoa?tag={{.Arc}}">{{.Text}}</a></li>
                {{else}}{{end}}
            </ul>
        </section>
        <style>
         body {
             font-family: helvetica, arial;
         }
         h1 {
             text-align:center;
             position:relative;
         }
         .page {
             width: 80%;
             max-width: 500px;
             margin: auto;
             margin-top: 40px;
             margin-bottom: 40px;
             padding: 80px;
             background: #FFFCF6;
             border: 1px solid #eee;
             box-shadow: 0 10px 6px -6px #777;
         }
         ul {
             border-top: 1px dotted #ccc;
             padding: 10px 0 0 0;
             -webkit-padding-start: 0;
         }
         li {
             padding-top: 10px;
         }
         a,
         a:visited {
             text-decoration: none;
             color: #6295b5;
         }
         a:active,
         a:hover {
             color: #7792a2;
         }
         p {
             text-indent: 1em;
         }
        </style>
    </body>
</html>`
	tmpl, err := template.New("webpage").Parse(htmlTemplate)
	if err != nil {
		return "", err
	}
	nowContext, sus := jsonData[entry]
	if !sus {
		return fmt.Sprintf("Cannot find story arc \"%s\"", entry), fmt.Errorf("cannot find key \"%s\"", entry)
	}
	buf := new(bytes.Buffer)
	err = tmpl.Execute(buf, nowContext)
	if err != nil {
		return "", err
	}
	return buf.String(), nil
}

func WebPageMode(jsonData map[string]StoryBlock, entry string) {
	pageGenerator := func(w http.ResponseWriter, r *http.Request) {
		params := r.URL.Query()
		tag := ""
		if len(params["tag"]) == 0 {
			tag = entry
		} else {
			tag = params["tag"][0]
		}
		htmlString, err := HTMLGenerator(jsonData, tag)
		if htmlString == "" && err != nil {
			log.Fatal(err)
		}
		_, err = fmt.Fprint(w, htmlString)
		if err != nil {
			log.Fatal(err)
		}
	}
	http.HandleFunc("/cyoa", pageGenerator)
	log.Fatal(http.ListenAndServe(":8081", nil))
}

func CommandGenerator(jsonData map[string]StoryBlock, entry string) (text string) {
	for _, val := range jsonData[entry].Story {
		text += fmt.Sprintln(val)
	}
	for idx, val := range jsonData[entry].Options {
		text += fmt.Sprintf("Option %d: %s\n", idx, val.Text)
	}
	return
}

func CommandMode(jsonData map[string]StoryBlock, entry string) {
	for {
		text := CommandGenerator(jsonData, entry)
		options := jsonData[entry].Options
		if len(options) == 0 {
			fmt.Println(text)
			break
		}
		fmt.Printf("%s\nPress valid number key to continue: ", text)
		var option int
		_, err := fmt.Scan(&option)
		if option < 0 || option >= len(options) {
			fmt.Println("Error: option out of range")
			continue
		}
		if err != nil {
			log.Fatal(err)
		}
		entry = options[option].Arc
	}
}

func main() {
	isCommandMode := flag.Bool("command", false, "run story game in terminal or default in http server")
	jsonFile := flag.String("file", "gopher.json", "the story json file name you imported")
	entry := flag.String("entry", "intro", "story game entrance name")
	flag.Parse()
	jsonData, err := JSONParser(*jsonFile)
	if err != nil {
		log.Fatal(err)
	}
	if *isCommandMode {
		CommandMode(jsonData, *entry)
	} else {
		WebPageMode(jsonData, *entry)
	}
}
