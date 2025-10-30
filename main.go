package main

import (
	"fmt"
	"os"
	"log"
	"bufio"
	"strings"
	"flag"
)

func main() {
	fmt.Println("Log parser starting ...")
	
	level := flag.String("level", "", "Log level to filter (e.g., INFO, ERROR)")
	flag.Parse()

	if flag.NArg() < 1 {
		log.Fatal("Usage: go run main.go [--level LEVEL] <logfile>")
	}
	fileName := flag.Arg(0)

	file, err := os.Open(fileName)
	if err != nil {
		log.Fatal(err)
	}

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, *level) {
			fmt.Println(line)
		}
	}
}

