package functions

import (
    "fmt"
    "os"
    "os/exec"
    "strconv"
    "strings"
)

func GetTerminalWidth() (int, error) {
    cmd := exec.Command("tput", "cols")
    cmd.Stdin = os.Stdin
    out, err := cmd.Output()
    if err != nil {
        fmt.Println("Error: ", err)
        return 0, err
    }
    lenOfT := strings.TrimSpace(string(out))
    lt, _ := strconv.Atoi(lenOfT)
    return lt, nil
}

func AlignASCII(input []string, alignType string) {
    terminalWidth, err := GetTerminalWidth()
    if err != nil {
        fmt.Println("Error receiving terminal width.")
        return
    }

    switch alignType {
    case "right":
        for _, line := range input {
            fmt.Println(fmt.Sprintf("%*s", terminalWidth, line))
        }
    case "left":
        for _, line := range input {
            fmt.Println(line)
        }
    case "center":
        for _, line := range input {
            padding := (terminalWidth - len(line)) / 2
            fmt.Println(strings.Repeat(" ", padding) + line)
        }
    case "justify":
        justifiedLines := Justify(input, terminalWidth)
		for _, line := range justifiedLines {
			fmt.Println(line)
		}
    default:
        fmt.Println("Invalid alignment type.")
    }
}

func Justify(input []string, terminalWidth int) []string {

    fmt.Println(input)
    isSpace := false
    for _, line := range input{
        isSpace = false
        if line == "      "{
            isSpace = true
        }
    } 
    fmt.Print(isSpace)
    return input
}

