package main

import (
	"bufio"
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"
	"time"
)

func quizStart(content [][]string) {
	notice := "Welcome to the quiz. After you have answered all the questions, we will output your test results.\nPress <Enter> to start quiz."
	fmt.Println(notice)
	lineReader := bufio.NewReader(os.Stdin)
	_, err := lineReader.ReadSlice('\n')
	if err != nil {
		log.Fatal(err)
	}

	// TODO:
	// Quiz Timer
	timer := time.NewTimer(30 * time.Second)
	go func() {
		fmt.Println(content)
	}()
	<-timer.C
}

func main() {
	csvFile := flag.String("csvfile", "problems.csv", "file path of default csv or your custom csv")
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
	rand.Shuffle(len(csvContent), func(i, j int) {
		csvContent[i], csvContent[j] = csvContent[j], csvContent[i]
	})
	quizStart(csvContent)
}
