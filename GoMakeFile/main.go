package main

import (
	"fmt"
	"gomake/utils"
	"log"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "usage: ./gomake <command> [target]\n")
		os.Exit(1)
	}

	filePath := "./GoMakefile"
	command := os.Args[1]

	switch command {
	case "test":
		fmt.Println("This is a test")
	case "open":

		firstLine, err := utils.ReadFirstLine(filePath)

		if err != nil {
			log.Fatal(err)
		}

		fmt.Println(firstLine)
	case "file":
		targets, err := utils.ParseFile(filePath)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(targets)
	case "execute":
		targets, err := utils.ParseFile(filePath)

		if err != nil {
			log.Fatal(err)
		}

		err = utils.ExecuteTarget(targets[os.Args[2]])
		if err != nil {
			log.Fatal(err)
		}
	case "rebuild":
		targets, err := utils.ParseFile(filePath)

		if err != nil {
			log.Fatal(err)
		}

		target, ok := targets[os.Args[2]]
		if !ok {
			log.Fatal("Target not found")
		}

		rebuild, err := utils.NeedsRebuilding(target)

		if err != nil {
			log.Fatal(err)
		}

		fmt.Println(rebuild)

	default:
		fmt.Fprintf(os.Stderr, "Command not supported!: %s", command)
	}
}
