package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// validateBrackets checks if brackets are properly balanced
func validateBrackets(input string) bool {
	count := 0
	for _, ch := range input {
		if ch == '[' {
			count++
		} else if ch == ']' {
			count--
		}
		if count < 0 {
			return false
		}
	}
	return count == 0
}

// decodeLine decodes a single line of encoded art text
func decodeLine(input string) (string, error) {
	// First validate brackets
	if !validateBrackets(input) {
		return "", fmt.Errorf("unbalanced brackets")
	}

	var result strings.Builder
	currentPos := 0

	for currentPos < len(input) {
		// Find next opening bracket
		start := strings.Index(input[currentPos:], "[")
		if start == -1 {
			// No more brackets, append remaining text
			result.WriteString(input[currentPos:])
			break
		}
		start += currentPos

		// Append any text before the bracket
		result.WriteString(input[currentPos:start])

		// Find matching closing bracket
		bracketCount := 1
		end := start + 1
		for end < len(input) && bracketCount > 0 {
			if input[end] == '[' {
				bracketCount++
			} else if input[end] == ']' {
				bracketCount--
			}
			end++
		}
		
		if bracketCount != 0 {
			return "", fmt.Errorf("unbalanced brackets")
		}
		end--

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