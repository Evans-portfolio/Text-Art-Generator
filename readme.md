# 🎨 Text Art Generator

A simple web application and command-line tool for transforming encoded patterns into beautiful text art.


## 📋 Features

- **Web interface** for easy encoding and decoding
- **Command-line support** for quick operations
- **Simple pattern syntax** for creating custom text art
- **Responsive design** that works on desktop and mobile
- **Error handling** with informative feedback

## ⚙️ Installation

### Prerequisites
- Go 1.15 or higher

### Clone the Repository
```bash
git clone https://gitea.koodsisu.fi/evanschepkwony1/art
cd art
```

### Build the Application
```bash
go build -o art-decoder
```

## 🚀 Running the Server

### Start the Web Server
```bash
# Start with default port (8080)
./art-decoder -w

# Start with custom port
./art-decoder -w 3000
```

### Access the Web Interface
Open your browser and navigate to:
```
http://localhost:9000
```

## 🖥️ Command-Line Usage

### Decode Mode (Default)
```bash
# Decode a string
./art-decoder "[5 *][3 #][5 *]"
# Output: *****###*****
```

### Encode Mode
```bash
# Encode a string
./art-decoder -e "*****###*****"
# Output: [5 *][3 #][5 *]
```

### Multi-line Mode
```bash
# Process multiple lines from stdin
./art-decoder -m
# to encode in multi-line mode 
./art-decoder -m -e
# to exit multi-line 
 press Ctrl+D (on Mac/Linux) or Ctrl+Z followed by Enter (on Windows)

```

## 🌐 HTTP Endpoints

The server provides the following endpoints:

| Endpoint | Method | Description | Status Code |
|----------|--------|-------------|------------|
| `/` | GET | Main page of the web interface | 200 OK |
| `/decoder` | POST | Process encoding/decoding requests | 200 OK |
| Any other path | GET | Not found page | 404 Not Found |

## 🔍 Pattern Syntax

Text art is created using a simple pattern syntax:

```
[count character]
```

Where:
- `count` is the number of repetitions
- `character` is the character to repeat

### Examples

| Pattern | Result |
|---------|--------|
| `[5 *][3 #][5 *]` | `*****###*****` |
| `[10 =][1 >]` | `==========>`|
| `[3 A][2  ][3 B]` | `AAA  BBB` |

## 📁 Project Structure

```
text-art-generator/
├── main.go                # Main application code
├── README.md              # This file
├── templates/
│   ├── index.html         # Main page template
└── static/
    └── styles.css         # CSS styles for the web interface
```

## 🔧 Configuration Options

| Flag | Description |
|------|-------------|
| `-e, --encode` | Run in encode mode (default is decode) |
| `-m, --multi` | Enable multi-line processing from stdin |
| `-w, --web [port]` | Start web server mode with optional port (default: 8080) |

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## 📄 creator

Created by Evans for Chris and other artists. Happy creating! 🎨