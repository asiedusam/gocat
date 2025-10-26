package main

import (
	"fmt"
	"gocat"
	"os"
)

func main() {

	args := os.Args

	if len(args) < 2 {
		fmt.Println("Usage: gocat <cat|ls|head|tail> [options] [files...]")
		os.Exit(1)
	}

	subCommand := args[1]

	switch subCommand {
	case "cat":
		gocat.CatCommand(args[2:])
	case "ls":
		gocat.LsCommand(args[2:])
	case "head":
		gocat.HeadCommand(args[2:])
	case "tail":
		gocat.TailCommand(args[2:])
	default:
		fmt.Println("Unknown subcommand:", subCommand)
		os.Exit(1)
	}

}
