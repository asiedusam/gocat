package gocat

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
)

func CatCommand(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: gocat cat <file1> [file2...]")
		return
	}

	for _, file := range args {
		f, err := os.Open(file)
		if err != nil {
			fmt.Printf("Error opening %s: %v\n", file, err)
			continue
		}
		io.Copy(os.Stdout, f)
		f.Close()
	}
}

func LsCommand(args []string) {
	directory := "."
	if len(args) > 0 {
		directory = args[0]
	}

	items, err := os.ReadDir(directory)
	if err != nil {
		fmt.Printf("Error reading directory %s: %v\n", directory, err)
		return
	}

	for _, item := range items {
		name := item.Name()
		if item.IsDir() {
			name += "/"
		}
		fmt.Println(name)
	}

}

func HeadCommand(args []string) {
	fs := flag.NewFlagSet("head", flag.ExitOnError)
	n := fs.Int("n", 10, "number of lines to show")
	fs.Parse(args)

	files := fs.Args()
	if len(files) < 1 {
		fmt.Println("Usage: gocat head [-n num] <file>")
		return
	}

	file, err := os.Open(files[0])
	if err != nil {
		fmt.Printf("Error opening %s: %v\n", files[0], err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	count := 0
	for scanner.Scan() {
		fmt.Println(scanner.Text())
		count++
		if count >= *n {
			break
		}
	}
}

func TailCommand(args []string) {
	fs := flag.NewFlagSet("tail", flag.ExitOnError)
	n := fs.Int("n", 10, "number of lines to show")
	fs.Parse(args)

	files := fs.Args()
	if len(files) < 1 {
		fmt.Println("Usage: gocat tail [-n num] <file>")
		return
	}

	file, err := os.Open(files[0])
	if err != nil {
		fmt.Printf("Error opening %s: %v\n", files[0], err)
		return
	}
	defer file.Close()

	lines := []string{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if len(lines) > *n {
		lines = lines[len(lines)-*n:]
	}
	for _, line := range lines {
		fmt.Println(line)
	}
}
