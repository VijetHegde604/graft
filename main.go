package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func extractLines(path string) []string {
	file, err := os.Open(path)
	check(err)
	defer file.Close()

	scanner := bufio.NewScanner(file)

	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	check(scanner.Err())
	return lines
}

func equalLines(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func main() {
	fmt.Printf("graft - a diff tool\n\n")

	pwd, err := os.Getwd()
	check(err)

	path1 := filepath.Join(pwd, "data1.txt")
	path2 := filepath.Join(pwd, "data2.txt")

	data1 := extractLines(path1)
	for i, line := range data1 {
		fmt.Printf("%d  %s\n", i+1, line)
	}

	fmt.Printf("\n\n=================================================================================\n\n")

	data2 := extractLines(path2)
	for i, line := range data2 {
		fmt.Printf("%d  %s\n", i+1, line)
	}

	fmt.Println()

	if !equalLines(data1, data2) {
		fmt.Println("They are not equal")
	} else {
		fmt.Println("They are equal")
	}
}
