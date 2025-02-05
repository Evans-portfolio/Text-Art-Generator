package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// decodeLine decodes a single line of encoded art text
func decodeLine(input string) (string, error) {
	var result strings.Builder
	currentPos := 0

	for currentPos < len(input) {
		// Find opening bracket
		start := strings.Index(input[currentPos:], "[")
		if start == -1 {
			// No more brackets, append remaining text
			result.WriteString(input[currentPos:])
			break
		}
		start += currentPos

		// Append any text before the bracket
		result.WriteString(input[currentPos:start])

		// Find closing bracket
		end := strings.Index(input[start:], "]")
		if end == -1 {
			return "", fmt.Errorf("unbalanced brackets")
		}
		end += start

		// Extract content between brackets
		content := input[start+1 : end]
		parts := strings.SplitN(content, " ", 2)
		if len(parts) != 2 || parts[1] == "" {
			return "", fmt.Errorf("invalid format inside brackets")
		}

		// Parse count
		count, err := strconv.Atoi(parts[0])
		if err != nil {
			return "", fmt.Errorf("invalid number")
		}

		// Append repeated string
		result.WriteString(strings.Repeat(parts[1], count))
		currentPos = end + 1
	}

	return result.String(), nil
}

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Error")
		return
	}

	result, err := decodeLine(os.Args[1])
	if err != nil {
		fmt.Println("Error")
		return
	}

	fmt.Println(result)
}
