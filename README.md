# ASCII Art Colorizer

A powerful command-line tool written in Go that converts text into stunning ASCII art banners with **optional color highlighting** for specific substrings. Supports multiple font styles and full terminal color customization.


## Features

- **🎨 Color Highlighting**: Color specific substrings within your ASCII art
- **🌈 8 Colors Available**: Red, Green, Yellow, Blue, Purple, Cyan, White
- **📝 Multiple Font Styles**: Choose from three distinct ASCII art styles
  - `standard` - Classic clean banner style
  - `shadow` - 3D shadow effect
  - `thinkertoy` - Artistic symbolic style
- **📱 Multi-line Support**: Use `\n` in your text for multiple lines
- **🎯 Case-Insensitive Matching**: Color substrings regardless of case
- **⚡ Fast Processing**: Efficient character lookup and rendering
- **🖥️ Terminal Compatible**: Works in any ANSI-compatible terminal

## Installation

### Prerequisites
- Go 1.16 or higher installed on your system

### Clone and Build

```bash
git clone https://github.com/Domitor12/ascii-art-colorizer-go.git
cd ascii-art-colorizer-go
go build -o ascii-color
```

### Or Run Directly

```bash
go build -o ascii-color && ./ascii-color "Hello World"
```

## Usage

### Basic Syntax

```bash
# No color - standard banner
go run . "your text here" [banner_style]

# Color mode - color entire text
go run . --color=<color> "your text here"

# Color mode - color specific substring
go run . --color=<color> <substring> "your text here"

# Color mode with custom banner
go run . --color=<color> --banner=<banner> <substring> "your text here"

# Banner only mode
go run . --banner=<banner> "your text here"
```

### Available Colors

| Color | Code |
|-------|------|
| 🔴 Red | `red` |
| 🟢 Green | `green` |
| 🟡 Yellow | `yellow` |
| 🔵 Blue | `blue` |
| 🟣 Purple | `purple` or `magenta` |
| 🔷 Cyan | `cyan` |
| ⚪ White | `white` |

### Available Banners

| Banner | File | Description |
|--------|------|-------------|
| `standard` | standard.txt | Classic clean style (default) |
| `shadow` | shadow.txt | 3D shadow effect |
| `thinkertoy` | thinkertoy.txt | Artistic symbol style |

## Examples

### 1. Basic ASCII Art (No Color)

```bash
go run . "Hello"
```

**Output:**
```
 _    _          _   _
| |  | |        | | | |
| |__| |   ___  | | | |   ___
|  __  |  / _ \ | | | |  / _ \
| |  | | |  __/ | | | | | (_) |
|_|  |_|  \___| |_| |_|  \___/
```

### 2. Color Entire Text

```bash
go run . --color=red "Hello World"
```

All characters of "Hello World" appear in **red**.

### 3. Color Specific Substring

```bash
go run . --color=red kit "a king kitten have kit"
```

Only the substring "kit" (and "kit" within "kitten") will be colored red:

```
a king kitten have kit
    ^^^ ^^^^        ^^^  (colored in red)
```

### 4. Color with Different Banner

```bash
go run . --color=blue --banner=shadow World "Hello World"
```

"World" appears in **blue** using the **shadow** banner style.

### 5. Multi-line Text with Color

```bash
go run . --color=green go "Hello\nGo World\nASCII Art"
```

### 6. Case-Insensitive Coloring

```bash
go run . --color=yellow HELLO "Hello hello HELLO"
```

All occurrences (regardless of case) will be colored yellow.

### 7. Combining Banner and Color

```bash
go run . --color=purple --banner=thinkertoy art "ASCII Art Generator"
```

## Advanced Examples

### Rainbow Effect (Multiple Commands)

```bash
# Create rainbow text by coloring different words separately
go run . --color=red Red "Red Green Blue"
go run . --color=green Green "Red Green Blue"  
go run . --color=blue Blue "Red Green Blue"
```

### Custom Banner with Substring Coloring

```bash
# Shadow banner with cyan coloring
go run . --color=cyan --banner=shadow cat "The cat sat on the mat"

# Thinkertoy banner with magenta coloring  
go run . --color=magenta --banner=thinkertoy Go "Let's Go Go lang"
```

### Complex Text Processing

```bash
# Multi-word with spaces
go run . --color=blue "Hello World" "Welcome to ASCII Art World"

# Punctuation handling
go run . --color=red "!" "Hello World!!!"

# Numbers and symbols
go run . --color=green "123" "Numbers: 123 456 789"
```

## Command Line Reference

| Command Format | Description |
|----------------|-------------|
| `go run . "text"` | Standard banner, no color |
| `go run . "text" shadow` | Shadow banner, no color |
| `go run . --color=red "text"` | Color entire text in red |
| `go run . --color=blue sub "text"` | Color only 'sub' in blue |
| `go run . --color=green --banner=shadow "text"` | Green text with shadow banner |
| `go run . --color=yellow sub --banner=thinkertoy "text"` | Yellow 'sub' with thinkertoy |
| `go run . --banner=shadow "text"` | Shadow banner only |

## How It Works

### Architecture

1. **Argument Parsing**: Parses command line flags (`--color`, `--banner`) and arguments
2. **Banner Loading**: Reads banner files containing ASCII art representations
3. **Character Mapping**: Maps ASCII characters (32-126) to their 8-line art blocks
4. **Substring Detection**: Finds all occurrences of the target substring (case-insensitive)
5. **Color Rendering**: Applies ANSI color codes to specific character positions
6. **Output Generation**: Prints 8 rows of ASCII art with embedded color codes

### Technical Details

- **Character Height**: 8 lines per character
- **Block Size**: 9 lines per character (8 art + 1 separator)
- **ASCII Range**: 32 (space) to 126 (tilde)
- **Color Implementation**: ANSI escape sequences `\033[38;2;R;G;Bm` or `\033[31m` style
- **Case-Insensitive**: Uses `strings.ToLower()` for matching while preserving original case in output

### Color Processing Logic

When coloring a substring:
1. Locates all occurrences of the substring (case-insensitive)
2. Marks character positions that fall within colored ranges
3. Renders each row, switching ANSI color codes on/off at boundaries
4. Maintains color state across character boundaries within the same row

## Error Handling

The program gracefully handles:

- **Missing arguments**: Shows usage instructions
- **Invalid color names**: Defaults to no color
- **Invalid banner styles**: Falls back to standard
- **Missing banner files**: Displays file not found error
- **Empty text input**: Exits without output

## Complete Usage Examples

```bash
# Color single letter
go run . --color=red a "banana"

# Color word boundary
go run . --color=blue the "the theory of everything"

# Multiple occurrences
go run . --color=green in "infinite within internal"

# Punctuation coloring
go run . --color=yellow "!" "Hello! World!"

# Shadow with color
go run . --color=cyan --banner=shadow Go "Go Programming"

# Thinkertoy with multiple words colored
go run . --color=magenta art "ASCII Art Generator"

# Multi-line with color
go run . --color=red World "Hello\nBeautiful World\nGoodbye"
```

## Project Structure

```
ascii-art-colorizer-go/
├── main.go              # Main program source code
├── standard.txt         # Standard banner font file
├── shadow.txt          # Shadow banner font file
├── thinkertoy.txt      # Thinkertoy banner font file
├── README.md           # This documentation
└── LICENSE             # License file
```

## Key Functions

| Function | Purpose |
|----------|---------|
| `loadBanner()` | Reads and parses banner file |
| `getCharArt()` | Extracts ASCII art for a character |
| `printWord()` | Prints word as ASCII art (no color) |
| `printWordWithColor()` | Prints word with colored substring |
| `getColorCode()` | Maps color names to ANSI codes |
| `parseColorArgs()` | Parses command line color arguments |

## Limitations

- Only supports printable ASCII characters (32-126)
- Color only works in ANSI-compatible terminals
- Banner files must be in the same directory
- Substring coloring applies to all occurrences
- Color cannot change within a single character

## Future Enhancements

- [ ] RGB color support (true color)
- [ ] Background colors
- [ ] Text alignment (left, center, right)
- [ ] Output to file with color codes preserved
- [ ] Support for custom banner files
- [ ] Gradient color effects
- [ ] Animation support
- [ ] Web-based version

## Contributing

Contributions are welcome! Here's how you can help:

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

### Development Setup

```bash
git clone https://github.com/Domitor12/ascii-art-colorizer-go.git
cd ascii-art-colorizer-go
go mod init ascii-color
go build
```

## License

This project is open source and available under the MIT License.

## Author

**VINCENT ONYECHEREM IKENNA**

- GitHub: [@yourusername](https://github.com/Domitor12)

## Acknowledgments

- Built with Go's standard library packages: `fmt`, `os`, `strings`
- ANSI color codes standard
- Inspired by classic ASCII art generators
- Banner file formats from common ASCII art collections

---

## Quick Reference Card

```bash
# No color
go run . "TEXT"
go run . "TEXT" shadow
go run . --banner=thinkertoy "TEXT"

# Color entire text
go run . --color=red "TEXT"
go run . --color=blue --banner=shadow "TEXT"

# Color substring
go run . --color=green sub "TEXT with sub"
go run . --color=cyan sub --banner=thinkertoy "TEXT sub"

# Multi-line
go run . --color=yellow "Line1\nLine2"

# Show help
go run .

**Transform your terminal into a colorful ASCII art gallery!** 🎨🌈

Made with ❤️ by VINCENT ONYECHEREM IKENNA
