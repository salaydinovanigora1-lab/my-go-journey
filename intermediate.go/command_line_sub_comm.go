package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {

	stringFlag := flag.String("user", "Guest", "Name of the user")
	flag.Parse()
	fmt.Println(*stringFlag)

	subcommand := flag.NewFlagSet("firstSub", flag.ExitOnError)
	subcommand2 := flag.NewFlagSet("secondSub", flag.ExitOnError)

	firstFlag := subcommand.Bool("processing", false, "Command processing status")
	secondFlag := subcommand2.Int("bytes", 1024, "Byte length of the result")

	flags2 := subcommand2.String("language", "Go", "Enter your language")

	if len(os.Args) < 2 {
		fmt.Println("This program requires additional commands")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "firstSub":
		subcommand.Parse(os.Args[2:])
		fmt.Println("subCommand1:")
		fmt.Println("Processing:", *firstFlag)
		fmt.Println("bytes:", *secondFlag)
	case "secondSub":
		subcommand2.Parse(os.Args[2:])
		fmt.Println("subCommand2:")
		fmt.Println("language:", *flags2)
	default:
		fmt.Println("no subcommand entered!")
		os.Exit(1)
	}
}
