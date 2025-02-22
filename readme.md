# Text Art Encoder/Decoder

A Go program that encodes and decodes text-based art using a custom compression algorithm. Created by Evans.

## Features

- **Single-line encoding/decoding**: Compress and decompress single lines of text
- **Multi-line support**: Process entire text art files with preserved formatting
- **Pattern recognition**: Encodes repeating characters into a compressed format
- **Command-line interface**: Easy to use CLI with multiple operation modes

## Installation

1. Ensure you have Go installed on your system
2. Clone this repository
3. Navigate to the project directory

## Usage

### Basic Commands

```bash
# Decode (default mode)
go run . "[3 a]bc"    # Output: "aaabc"

# Encode
go run . -e "aaabc"   # Output: "[3 a]bc"

# Multi-line mode
go run . -m < art.txt        # Decode multi-line art
go run . -e -m < art.txt     # Encode multi-line art
```

### Command Line Arguments

- `-e, --encode`: Enable encoding mode
- `-m, --multi`: Enable multi-line processing
- No flags: Default to single-line decoding mode

### Examples

1. Encoding text:
```bash
$ go run . -e "######-_-_-_-_-#####"
Output: [6 #]-_-_-_-_-[5 #]
```

2. Decoding text:
```bash
$ go run . "[6 #]-_-_-_-_-[5 #]"
Output: ######-_-_-_-_-#####
```

3. Processing files:
```bash
# Encode art from file
go run . -e < input.txt > encoded.txt

# Decode art from file
go run . < encoded.txt > decoded.txt
```

## Compression Format

The program uses a simple compression format:
- `[n c]`: Represents n repetitions of character c
- Example: `[3 a]` expands to `aaa`
- Non-repeating characters are left as-is

## Error Handling

The program includes robust error handling for:
- Unbalanced brackets
- Invalid number format
- Empty brackets
- Missing arguments in compressed format
- Improper spacing in compressed format

## Code Structure

- `main.go`: Entry point and command-line processing
- `encode.go`: Encoding logic
- `decode.go`: Decoding logic
- `utils.go`: Helper functions and validations

## Project Structure

```
.
├── README.md
├── go.mod
├── main.go
└── examples/
    ├── input.txt
    └── encoded.txt
```

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Authors

- **Evans** - *Initial work*

## Acknowledgments

- Thanks to everyone who contributed to testing and feedback
- Inspired by the need for efficient text art storage

