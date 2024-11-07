package functions

import (
    "fmt"
    "strings"
)

func PrintASCII(str []string, input string, alignType string) {
    var result []string
    line := 0

    for _, f := range input {
        if f < 32 || f > 128 {
            fmt.Println("error input")
            return
        }
    }

    input = strings.ReplaceAll(input, "\\n", "\n")
    inpu := strings.Split(input, "\n")
    b := false

    for _, f := range inpu {
        var sentence [8]string
        if f != "" {
            for i := 0; i < 8; i++ {
                for _, letter := range f {
                    line = 1 + int(letter-32)*9 + i
                    sentence[i] += str[line]
                }
                result = append(result, sentence[i])
            }
            b = true
        } else if f == "" && b {
            result = append(result, "")
        }
        b = true
    }

    AlignASCII(result, alignType)
}
