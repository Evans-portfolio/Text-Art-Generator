package main

import (
	"bufio"
	"fmt"
	"html/template"
	"log"
	"net/http"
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
	webServer bool
	port      string
}

type PageData struct {
	Result     string
	StatusCode int
	IsEncoded  bool
	Error      string
	Input      string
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

		// Check if content is empty
		if len(content) == 0 {
			return "", fmt.Errorf("Error\nempty brackets are invalid")
		}

		// Check if there's at least one space
		spaceIndex := strings.Index(content, " ")
		if spaceIndex == -1 {
			return "", fmt.Errorf("Error\nthe arguments are not separated by a space")
		}

		// Split into number and character parts
		numStr := strings.TrimSpace(content[:spaceIndex])
		charPart := content[spaceIndex+1:]

		// Check if second argument exists and is not empty
		if len(charPart) == 0 {
			return "", fmt.Errorf("Error\nthere is no second argument")
		}

		// Try to convert the first part to a number
		count, err := strconv.Atoi(numStr)
		if err != nil {
			return "", fmt.Errorf("Error\nfirst argument is not a number")
		}

		result.WriteString(strings.Repeat(charPart, count))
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
			if count > 1 {
				result.WriteString(fmt.Sprintf("[%d %c]", count, current))
			} else {
				result.WriteString(strings.Repeat(string(current), count))
			}
			current = input[i]
			count = 1
		}
	}

	// Handle the last group
	if count > 1 {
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

// startWebServer initializes and starts the web server
func startWebServer(config Config) {
	// Load templates ,error handling and create and variable template
	tmpl := template.Must(template.ParseFiles("templates/index.html"))

	// Handle static files and remove the prefix static for the file server
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Handle main page also creating a pointer r very useful 
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusOK)
		tmpl.Execute(w, &PageData{})
	})

	// Handle decoder/encoder endpoint
	http.HandleFunc("/decoder", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		
		input := r.FormValue("input")
		mode := r.FormValue("mode")
		
		if strings.TrimSpace(input) == "" {
			data := PageData{
				Error:      "Input cannot be empty",
				StatusCode: http.StatusBadRequest,
				Input:      input,
			}
			w.WriteHeader(http.StatusBadRequest)
			tmpl.Execute(w, data)
			return
		}
		
		var result string
		var err error
		
		if mode == "encode" {
			result = encodeLine(input)
		} else {
			result, err = decodeLine(input)
			if err != nil {
				data := PageData{
					Error:      err.Error(),
					StatusCode: http.StatusBadRequest,
					Input:      input,
				}
				w.WriteHeader(http.StatusBadRequest)
				tmpl.Execute(w, data)
				return
			}
		}
		
		data := PageData{
			Result:     result,
			StatusCode: http.StatusOK,
			IsEncoded:  mode == "encode",
			Input:      input,
		}
		w.WriteHeader(http.StatusOK)
		tmpl.Execute(w, data)
	})

	portAddr := ":" + config.port
	log.Printf("Server starting on http://localhost%s\n", portAddr)
	log.Fatal(http.ListenAndServe(portAddr, nil))
}
func main() {
    config := Config{
        mode:      Decode,
        multiLine: false,
        webServer: false, 
        port:      "9000",
    }

    // Parse command line flags
    args := os.Args[1:]
    directInput := ""

    for i := 0; i < len(args); i++ {
        switch args[i] {
        case "-m", "--multi":
            config.multiLine = true
        case "-e", "--encode":
            config.mode = Encode
        case "-w", "--web":
            config.webServer = true
            if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
                config.port = args[i+1]
                i++
            }
        default:
            if !config.multiLine && !config.webServer {
                // Store the input for single line processing
                directInput = args[i]
            }
        }
    }
	// Start web server if requested

    if config.webServer {
		startWebServer(config)
		return
	}

	// Process direct input if provided
	if directInput != "" {
		if config.mode == Decode {
			result, err := decodeLine(directInput)
			if err != nil {
				fmt.Print(err)
				return
			}
			fmt.Println(result)
		} else {
			result := encodeLine(directInput)
			fmt.Println(result)
		}
		return  
	}

	// Handle multi-line mode
	if config.multiLine {
		if err := processMultiLine(config); err != nil {
			fmt.Println("Error")
			return
		}
	} else {
		fmt.Println("No input provided. Use -w to start web server or provide input as an argument.")
		fmt.Println("Usage:")
		fmt.Println("  ./art-decoder [input]               - Process single line input (decode by default)")
		fmt.Println("  ./art-decoder -e [input]            - Encode single line input")
		fmt.Println("  ./art-decoder -m                    - Multi-line decode mode (read from stdin)")
		fmt.Println("  ./art-decoder -m -e                 - Multi-line encode mode (read from stdin)")
		fmt.Println("  ./art-decoder -w [port]             - Start web server (default port: 9000)")
	}
}