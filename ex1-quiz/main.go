package main

import (
	"bufio"
	"context"
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"
	"time"
)

func quizBody(content [][]string, countTotal int, countCorrect *int,
	cancel context.CancelFunc) {
	for i := range countTotal {
		question := content[i][0]
		fmt.Println(question)
		lineReader := bufio.NewReader(os.Stdin)
		input, err := lineReader.ReadSlice('\n')
		if err != nil {
			log.Fatal(err)
		}
		answer := strings.ToLower(
			strings.TrimSpace(string(input)))
		content[i][1] = strings.ToLower(
			strings.TrimSpace(content[i][1]))
		if answer == content[i][1] {
			*countCorrect += 1
		}
	}
	cancel()
}

func quizStart(content [][]string, timeoutSecond int) {
	notice := "Welcome to the quiz. "
	notice += "\nAfter you have answered all the questions,"
	notice += " we will output your test results."
	notice += "\nPress <Enter> to start quiz."
	fmt.Println(notice)
	lineReader := bufio.NewReader(os.Stdin)
	_, err := lineReader.ReadSlice('\n')
	if err != nil {
		log.Fatal(err)
	}

	countTotal, countCorrect := len(content), 0
	ctx, cancel := context.WithCancel(context.Background())
	go quizBody(content, countTotal, &countCorrect, cancel)
	go func() {
		<-time.After(time.Duration(timeoutSecond) * time.Second)
		fmt.Println("Timeout", timeoutSecond*1000, "ms.")
		cancel()
	}()
	<-ctx.Done()
	fmt.Println("Total:", countTotal, ", Correct:", countCorrect)
}

func main() {
	csvFile := flag.String("csvfile", "problems.csv",
		"file path of default csv or your custom csv")
	shuffleQuestion := flag.Bool("shuffle", false,
		"shuffle question list or default not")
	timeoutSecond := flag.Int("timeout", 30,
		"customize the timeout duration or "+
			"set the duration to 30 seconds")
	flag.Parse()
	file, err := os.ReadFile(*csvFile)
	if err != nil {
		log.Fatal(err)
		os.Exit(1)
	}
	reader := csv.NewReader(strings.NewReader(string(file)))
	csvContent, err := reader.ReadAll()
	if err != nil {
		log.Fatal(err)
	}
	if *shuffleQuestion {
		rand.Shuffle(len(csvContent), func(i, j int) {
			csvContent[i], csvContent[j] = csvContent[j],
				csvContent[i]
		})
	}
	quizStart(csvContent, *timeoutSecond)
}
