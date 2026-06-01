package main

import (
	"fmt"
	"os"
	"strings"
)

// Each ASCII character is 8 lines tall. This is a constant because ALL banner files (standard, shadow, thinkertoy) use 8 lines per character. Using a named constant makes the code more readable and maintainable
// If the format ever changes, we only gneed to update this one value
const charHeight = 8

// ASCII table starts from space ' ' (code 32). Printable ASCII characters range from 32 (space) to 126 (tilde). We store space at index 0 in our banner parsing, so we subtract this value
// This constant makes the calculation clear: index = asciiCode - asciiStart
const asciiStart = 32

// Each character block = 8 lines + 1 empty separator. In the banner file format, each character occupies 9 lines: - 8 lines for the actual ASCII art
// - 1 empty line as a separator between characters
// This makes it easier to parse individual characters from the banner file
const blockSize = 9

// ANSI color codes for terminal output. These are escape sequences that change text color in the terminal. The format is: \033[38;2;R;G;Bm for RGB colors
// Or use predefined colors: \033[31m for red, \033[32m for green, etc.
const (
	colorReset  = "\033[0m"  // Resets color back to default
	colorRed    = "\033[31m" // Red color
	colorGreen  = "\033[32m" // Green color
	colorYellow = "\033[33m" // Yellow color
	colorBlue   = "\033[34m" // Blue color
	colorPurple = "\033[35m" // Purple/Magenta color
	colorCyan   = "\033[36m" // Cyan color
	colorWhite  = "\033[37m" // White color
)

// Color mapping - maps color names to their ANSI codes. This allows users to specify colors by name (e.g., --color=red)
func getColorCode(colorName string) string {
	switch strings.ToLower(colorName) {
	case "red":
		return colorRed
	case "green":
		return colorGreen
	case "yellow":
		return colorYellow
	case "blue":
		return colorBlue
	case "purple", "magenta":
		return colorPurple
	case "cyan":
		return colorCyan
	case "white":
		return colorWhite
	default:
		// If color not recognized, default to reset (no color)
		return colorReset
	}
}

// Function to load banner file into memory. Takes a filename (e.g., "standard.txt") and returns the file content as lines. Also Returns two values: the lines slice and any error that occurred
// This is a helper function that encapsulates file reading logic
func loadBanner(filename string) ([]string, error) {
	// os.ReadFile reads the entire file into memory
	// Returns the file data as bytes and any error (file not found, permissions, etc.)
	data, err := os.ReadFile(filename)

	// Checks if there was an error reading the file. In Go, we always check errors immediately after they occur
	if err != nil {
		// Return nil for the data and the error to the caller. The caller will handle the error appropriately
		return nil, err
	}

	// Convert the byte slice to a string and split by newline characters. strings.Split divides the text wherever it finds "\n"
	// This creates a slice where each element is one line from the file. Return the lines slice and nil (no error)
	return strings.Split(string(data), "\n"), nil
}

// Function to get ASCII-art lines for a character and takes a character (rune) and the banner lines slice. Also returns the 8 lines that form the ASCII art for that character
// This function encapsulates the logic of locating a character in the banner file
func getCharArt(char rune, bannerLines []string) []string {
	// Calculating the index where this character's art starts in the banner file using Formula: (ASCII_code - starting_ASCII) * block_size
	// Example: 'A' (65) -> (65 - 32) * 9 = 33 * 9 = 297. This means 'A' starts at line 297 in the banner file
	index := (int(char) - asciiStart) * blockSize

	// Return a slice of 8 lines starting at the calculated index
	// This extracts exactly the 8 lines that form the character's ASCII art
	// bannerLines[index : index+charHeight] means "from index to index+7"
	return bannerLines[index : index+charHeight]
}

// Function to print a word with colored substring
// Takes word, banner lines, color code, and substring to color
// Prints the word as ASCII art with specific characters colored
func printWordWithColor(word string, bannerLines []string, colorCode string, substring string) {
	// If no substring specified, color the entire word
	if substring == "" {
		// Print the entire word in color
		for i := 0; i < charHeight; i++ {
			for _, char := range word {
				if char < 32 || char > 126 {
					continue
				}
				charArt := getCharArt(char, bannerLines)
				// Print colored character
				fmt.Print(colorCode + charArt[i] + colorReset)
			}
			fmt.Println()
		}
		return
	}

	// Find all occurrences of substring in the word
	// We need to track positions to know which characters to color
	// Convert both to lowercase for case-insensitive matching, but preserve original case for output
	lowerWord := strings.ToLower(word)
	lowerSubstring := strings.ToLower(substring)

	// Store positions where coloring should start and end
	type colorRange struct {
		start int
		end   int
	}
	var colorRanges []colorRange

	// Find all occurrences of substring
	startPos := 0
	for {
		index := strings.Index(lowerWord[startPos:], lowerSubstring)
		if index == -1 {
			break
		}
		actualStart := startPos + index
		colorRanges = append(colorRanges, colorRange{
			start: actualStart,
			end:   actualStart + len(substring),
		})
		startPos = actualStart + 1
	}

	// For each row of ASCII art
	for i := 0; i < charHeight; i++ {
		// Track current position in the word
		charPos := 0
		// Track if we're currently inside a colored section
		inColor := false

		// For each character in the word
		for j, char := range word {
			if char < 32 || char > 126 {
				charPos++
				continue
			}

			// Check if current position should be colored
			shouldColor := false
			for _, cr := range colorRanges {
				if j >= cr.start && j < cr.end {
					shouldColor = true
					break
				}
			}

			// Get character art
			charArt := getCharArt(char, bannerLines)

			// Print with or without color
			if shouldColor {
				if !inColor {
					fmt.Print(colorCode)
					inColor = true
				}
				fmt.Print(charArt[i])
			} else {
				if inColor {
					fmt.Print(colorReset)
					inColor = false
				}
				fmt.Print(charArt[i])
			}
			charPos++
		}
		// Reset color at end of row if needed
		if inColor {
			fmt.Print(colorReset)
		}
		fmt.Println()
	}
}

// Function to print one word in ASCII-art (no color)
// Takes a word (string) and the loaded banner lines
// Prints the word as ASCII art, 8 rows tall, with characters side by side
// This function handles the core logic of converting text to ASCII art
func printWord(word string, bannerLines []string) {
	// Loop through each of the 8 rows (height of each character)
	// i represents the current row number (0-7)
	for i := 0; i < charHeight; i++ {
		// For the current row, process each character in the word
		// This builds the ASCII art horizontally across the screen
		for _, char := range word {
			// Check if the character is within printable ASCII range
			// Printable ASCII codes: 32 (space) to 126 (tilde)
			// Characters outside this range (emojis, special Unicode) are ignored
			if char < 32 || char > 126 {
				continue // Skip this character and move to the next one
			}

			// Get the 8 lines of ASCII art for this character
			// This returns a slice of 8 strings, one for each row
			charArt := getCharArt(char, bannerLines)

			// Print the current row (i) of this character's ASCII art
			// charArt[i] gives the specific row for this character
			// Use fmt.Print (not Println) to keep characters on the same line
			fmt.Print(charArt[i])
		}
		// After finishing all characters for this row, print a newline
		// This moves to the next row of the ASCII art
		fmt.Println()
	}
}

// Function to parse command line arguments for color mode
// Returns: colorCode, substringToColor, textToDisplay, bannerFile, error
func parseColorArgs(args []string) (string, string, string, string, error) {
	// Expected format: --color=<color> [substring] "text"
	// Example: --color=red kit "a king kitten have kit"

	// Check if first argument starts with --color=
	if !strings.HasPrefix(args[1], "--color=") {
		return "", "", "", "", fmt.Errorf("invalid color flag format")
	}

	// Extract color from --color=<color>
	colorPart := strings.TrimPrefix(args[1], "--color=")
	colorCode := getColorCode(colorPart)

	// Default banner is standard
	bannerFile := "standard.txt"

	var substring string
	var text string

	// Check if there's a banner flag
	nextIndex := 2
	if len(args) > nextIndex && strings.HasPrefix(args[nextIndex], "--banner=") {
		bannerFlag := strings.TrimPrefix(args[nextIndex], "--banner=")
		bannerFile = bannerFlag + ".txt"
		nextIndex++
	}

	// Determine if we have a substring or direct text
	if len(args) > nextIndex+1 && !strings.HasPrefix(args[nextIndex+1], "--") {
		// Pattern: --color=red substring "text"
		substring = args[nextIndex]
		text = args[nextIndex+1]
	} else if len(args) > nextIndex {
		// Pattern: --color=red "text" (no substring specified)
		text = args[nextIndex]
		substring = "" // Empty means color entire string
	} else {
		return "", "", "", "", fmt.Errorf("missing text argument")
	}

	return colorCode, substring, text, bannerFile, nil
}

// ========== MAIN FUNCTION - PROGRAM STARTS HERE ==========
// This is the entry point of the program - execution begins here
func main() {
	// Validate command line arguments
	// We need at least 1 argument
	if len(os.Args) < 2 {
		// Print usage instructions to help the user
		fmt.Println("Usage: go run . [OPTION] [STRING]")
		fmt.Println("Options:")
		fmt.Println("  --color=<color> <substring> \"text\"  - Color specific substring")
		fmt.Println("  --banner=<banner>                    - Specify banner (standard, shadow, thinkertoy)")
		fmt.Println("Example: go run . --color=red kit \"a king kitten have kit\"")
		fmt.Println("Example: go run . --color=blue \"Hello World\"")
		fmt.Println("Example: go run . \"Hello\"")
		return
	}

	// Check if we're in color mode (--color flag present)
	if strings.HasPrefix(os.Args[1], "--color=") {
		// Parse color arguments
		colorCode, substring, text, bannerFile, err := parseColorArgs(os.Args)
		if err != nil {
			fmt.Println("Usage: go run . --color=<color> <substring to be colored> \"something\"")
			fmt.Println("Example: go run . --color=red kit \"a king kitten have kit\"")
			return
		}

		// Load the banner file
		bannerLines, err := loadBanner(bannerFile)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		// Handle \n in input - split by literal backslash-n
		words := strings.Split(text, "\\n")

		// Process each word/line
		for i, word := range words {
			if i > 0 {
				fmt.Println()
			}
			if word == "" {
				continue
			}
			// Print with color
			printWordWithColor(word, bannerLines, colorCode, substring)
		}
		return
	}

	// Check for banner flag without color
	if len(os.Args) >= 2 && strings.HasPrefix(os.Args[1], "--banner=") {
		bannerFlag := strings.TrimPrefix(os.Args[1], "--banner=")
		bannerFile := bannerFlag + ".txt"

		if len(os.Args) < 3 {
			fmt.Println("Usage: go run . --banner=<banner> \"text\"")
			return
		}

		text := os.Args[2]

		// Load the banner file
		bannerLines, err := loadBanner(bannerFile)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		// Handle \n in input
		words := strings.Split(text, "\\n")

		for i, word := range words {
			if i > 0 {
				fmt.Println()
			}
			if word == "" {
				continue
			}
			printWord(word, bannerLines)
		}
		return
	}

	// Default mode: just text with standard banner
	input := os.Args[1]
	bannerFile := "standard.txt"

	// Check if user specified a banner in default mode
	if len(os.Args) == 3 {
		switch os.Args[2] {
		case "standard":
			bannerFile = "standard.txt"
		case "shadow":
			bannerFile = "shadow.txt"
		case "thinkertoy":
			bannerFile = "thinkertoy.txt"
		default:
			bannerFile = "standard.txt"
		}
	}

	// Load the banner file
	bannerLines, err := loadBanner(bannerFile)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	// Handle \n in input
	words := strings.Split(input, "\\n")

	// Process each word/line
	for i, word := range words {
		if i > 0 {
			fmt.Println()
		}
		if word == "" {
			continue
		}
		printWord(word, bannerLines)
	}
}
