package main

import (
	_ "embed"
	"fmt"
	"io/fs"
	"log"
	"os"
)

//go:embed example.txt
var content string

func main() {
	fmt.Println("Embedded content:", content)

	basicsContent, err := os.ReadFile("basics/hello.txt")
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	fmt.Println("Embedded file content:", string(basicsContent))

	err = fs.WalkDir(os.DirFS("."), "basics", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			fmt.Println(err)
			return err
		}
		fmt.Println(path)
		return nil
	})

	if err != nil {
		log.Fatal(err)
	}
}
