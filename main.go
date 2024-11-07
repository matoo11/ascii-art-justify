package main

import (
	"fmt"
	"os"
	"piscine/functions"
	"strings"
)

func main() {
	if len(os.Args) < 2 || len(os.Args) > 4 {
		fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]\nExample: go run . --align=right something standard")
		return
	}

	var (
		file       []byte
		err        error
		alignType  string = "left" 
		input      string
		bannerType string = "standard" 
	)

	if strings.HasPrefix(os.Args[1], "--align=") {
		alignType = strings.TrimPrefix(os.Args[1], "--align=")

		switch alignType {
		case "right", "left", "center", "justify":
		default:
			fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]\nExample: go run . --align=right something standard")
			fmt.Println("Invalid alignment type. Valid options: right, left, center, justify")
			return
		}

		if len(os.Args) > 2 {
			input = os.Args[2]
		}
		if len(os.Args) == 4 {
			bannerType = os.Args[3]
		}

	} else {
		input = os.Args[1]

		if len(os.Args) == 3 {
			bannerType = os.Args[2]
		}
	}

	switch bannerType {
	case "standard":
		file, err = os.ReadFile("standard.txt")
	case "shadow":
		file, err = os.ReadFile("shadow.txt")
	case "thinkertoy":
		file, err = os.ReadFile("thinkertoy.txt")
	default:
		fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]\nExample: go run . --align=right something standard")
		fmt.Println("Invalid banner type. Options: standard, shadow, thinkertoy")
		return
	}

	if err != nil {
		fmt.Println("Error reading banner file:", err)
		return
	}

	str := strings.Split(string(file), "\n")

	functions.PrintASCII(str, input, alignType)
}
