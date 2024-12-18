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

	for _, line := range input {
		if len(line) > terminalWidth {
			fmt.Println("ERROR: Input exceeds terminal width")
			return
		}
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
	justified := make([]string, len(input))

	if len(input) == 0 {
		return justified
	}

	// Check if any line is wider than terminal width
	for _, line := range input {
		if len(line) > terminalWidth {
			return input
		}
	}

	// Find vertical gaps (positions where there are multiple spaces in all lines)
	wordBoundaries := make([]int, 0)
	pos := 0
	for pos < len(input[0]) {
		isGap := true
		gapWidth := 0

		// Check if we have a vertical gap of at least 3 spaces wide
		for gapWidth < 3 && pos+gapWidth < len(input[0]) {
			isVerticalSpace := true
			for _, line := range input {
				if pos+gapWidth >= len(line) || line[pos+gapWidth] != ' ' {
					isVerticalSpace = false
					break
				}
			}
			if !isVerticalSpace {
				isGap = false
				break
			}
			gapWidth++
		}

		if isGap && gapWidth >= 3 {
			wordBoundaries = append(wordBoundaries, pos)
			pos += gapWidth
		} else {
			pos++
		}
	}

	// If no word boundaries found or only one word, return original
	if len(wordBoundaries) <= 1 {
		return input
	}

	// Group consecutive boundary positions to find gap ranges
	gaps := make([][2]int, 0)
	for i := 0; i < len(wordBoundaries); i++ {
		start := wordBoundaries[i]
		end := start

		// Find the end of this gap
		for i+1 < len(wordBoundaries) && wordBoundaries[i+1] == end+1 {
			i++
			end = wordBoundaries[i]
		}

		gaps = append(gaps, [2]int{start, end})
	}

	// Calculate new spacing
	totalCurrentSpaces := 0
	for _, gap := range gaps {
		totalCurrentSpaces += gap[1] - gap[0] + 1
	}

	extraSpaces := terminalWidth - (len(input[0]) - totalCurrentSpaces)
	spacesPerGap := extraSpaces / len(gaps)
	remainingSpaces := extraSpaces % len(gaps)

	// Create justified lines
	for i, line := range input {
		var justifiedLine strings.Builder
		currentPos := 0

		for j, gap := range gaps {
			// Add content before gap
			justifiedLine.WriteString(line[currentPos:gap[0]])

			// Calculate spaces for this gap
			spaces := spacesPerGap
			if j < remainingSpaces {
				spaces++
			}

			justifiedLine.WriteString(strings.Repeat(" ", spaces))
			currentPos = gap[1] + 1
		}

		// Add remaining content after last gap
		if currentPos < len(line) {
			justifiedLine.WriteString(line[currentPos:])
		}

		justified[i] = justifiedLine.String()
	}

	return justified
}
