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

	targetName := os.Args[1]

	targets, err := utils.ParseFile(targetName)

	if err != nil {
		log.Fatal(err)
	}

	target, ok := targets[targetName]

	if !ok {
		fmt.Fprintf(os.Stderr, "Target not found \n")
		os.Exit(1)
	}

	rebuild, err := utils.NeedsRebuilding(target)

	if err != nil {
		log.Fatal(err)
	}

	if rebuild {
		err := utils.ExecuteTarget(target)

		if err != nil {
			log.Fatal(err)
		} else {
			fmt.Printf("Target %s is already up to date", targetName)
		}
	}
}
