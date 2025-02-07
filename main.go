package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ANSI color codes
const (
	Reset   = "\033[0m"
	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
)

var colors = map[string]string{
	"red":     Red,
	"green":   Green,
	"yellow":  Yellow,
	"blue":    Blue,
	"magenta": Magenta,
	"cyan":    Cyan,
}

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
	if !validateBrackets(input) {
		return "", fmt.Errorf("unbalanced brackets")
	}

	var result strings.Builder
	currentPos := 0

	for currentPos < len(input) {
		start := strings.Index(input[currentPos:], "[")
		if start == -1 {
			result.WriteString(input[currentPos:])
			break
		}
		start += currentPos

		result.WriteString(input[currentPos:start])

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

		content := input[start+1 : end]
		parts := strings.SplitN(content, " ", 2)
		
		// Basic validation for the original format
		if len(parts) != 2 || parts[1] == "" {
			return "", fmt.Errorf("invalid format inside brackets")
		}

		count, err := strconv.Atoi(strings.TrimSpace(parts[0]))
		if err != nil {
			return "", fmt.Errorf("invalid number")
		}

		// Check if there's a color specified (as an extra feature)
		colorParts := strings.SplitN(parts[1], " ", 2)
		if len(colorParts) == 2 {
			if color, exists := colors[strings.ToLower(colorParts[1])]; exists {
				result.WriteString(color)
				result.WriteString(strings.Repeat(colorParts[0], count))
				result.WriteString(Reset)
			} else {
				// If color is invalid, treat the whole thing as the character to repeat
				result.WriteString(strings.Repeat(parts[1], count))
			}
		} else {
			result.WriteString(strings.Repeat(parts[1], count))
		}

		currentPos = end + 1
	}

	return result.String(), nil
}

// decodeMultiLine decodes multiple lines of encoded art
func decodeMultiLine(input []string) ([]string, error) {
	var result []string
	for _, line := range input {
		if len(strings.TrimSpace(line)) == 0 {
			result = append(result, "")
			continue
		}
		
		decoded, err := decodeLine(line)
		if err != nil {
			return nil, err
		}
		result = append(result, decoded)
	}
	return result, nil
}

func main() {
	isMultiLine := false
	args := os.Args[1:]
	
	if len(args) > 0 && (args[0] == "-m" || args[0] == "--multi") {
		isMultiLine = true
		args = args[1:]
	}

	if isMultiLine {
		var lines []string
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			lines = append(lines, scanner.Text())
		}

		if err := scanner.Err(); err != nil {
			fmt.Println("Error")
			return
		}

		result, err := decodeMultiLine(lines)
		if err != nil {
			fmt.Println("Error")
			return
		}

		for _, line := range result {
			fmt.Println(line)
		}
	} else {
		if len(args) != 1 {
			fmt.Println("Error")
			return
		}

		result, err := decodeLine(args[0])
		if err != nil {
			fmt.Println("Error")
			return
		}

		fmt.Println(result)
	}
}