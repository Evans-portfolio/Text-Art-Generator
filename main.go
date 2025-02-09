package main

import (
    "bufio"
    "fmt"
    "os"
    "strconv"
    "strings"
)

type Mode int

const (
    Decode Mode = iota
    Encode
)

type Config struct {
    mode      Mode
    multiLine bool
}

// decodeLine handles single line decoding
func decodeLine(input string) (string, error) {
    if !validateBrackets(input) {
        return "", fmt.Errorf("Error\nunbalanced brackets")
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
            return "", fmt.Errorf("Error\nunbalanced brackets")
        }
        end--

        content := input[start+1 : end]
        parts := strings.SplitN(content, " ", 2)

        if len(parts) != 2 || parts[1] == "" {
            return "", fmt.Errorf("Error\ninvalid format")
        }

        count, err := strconv.Atoi(strings.TrimSpace(parts[0]))
        if err != nil {
            return "", fmt.Errorf("Error\nfirst argument is not a number")
        }

        result.WriteString(strings.Repeat(parts[1], count))
        currentPos = end + 1
    }

    return result.String(), nil
}

// encodeLine handles single line encoding
func encodeLine(input string) string {
    if len(input) == 0 {
        return ""
    }

    var result strings.Builder
    current := input[0]
    count := 1

    for i := 1; i < len(input); i++ {
        if input[i] == current {
            count++
        } else {
            if count > 3 {
                result.WriteString(fmt.Sprintf("[%d %c]", count, current))
            } else {
                result.WriteString(strings.Repeat(string(current), count))
            }
            current = input[i]
            count = 1
        }
    }

    // Handle the last group
    if count > 3 {
        result.WriteString(fmt.Sprintf("[%d %c]", count, current))
    } else {
        result.WriteString(strings.Repeat(string(current), count))
    }

    return result.String()
}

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

func processMultiLine(config Config) error {
    scanner := bufio.NewScanner(os.Stdin)
    for scanner.Scan() {
        line := scanner.Text()
        if config.mode == Decode {
            result, err := decodeLine(line)
            if err != nil {
                return err
            }
            fmt.Println(result)
        } else {
            result := encodeLine(line)
            fmt.Println(result)
        }
    }
    return scanner.Err()
}

func main() {
    config := Config{
        mode:      Decode,
        multiLine: false,
    }

    // Parse command line flags
    args := os.Args[1:]
    for i := 0; i < len(args); i++ {
        switch args[i] {
        case "-m", "--multi":
            config.multiLine = true
        case "-e", "--encode":
            config.mode = Encode
        default:
            if !config.multiLine {
                // Single line mode
                if config.mode == Decode {
                    result, err := decodeLine(args[i])
                    if err != nil {
                        fmt.Print(err)
                        return
                    }
                    fmt.Println(result)
                } else {
                    result := encodeLine(args[i])
                    fmt.Println(result)
                }
                return
            }
        }
    }

    // Handle multi-line mode
    if config.multiLine {
        if err := processMultiLine(config); err != nil {
            fmt.Println("Error")
            return
        }
    }
}