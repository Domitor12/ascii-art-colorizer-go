package main

import (
	"fmt"
	"os"
	"strings"
)

// Each ASCII character is 8 lines tall
const charHeight = 8

// ASCII table starts from space ' ' (code 32)
const asciiStart = 32

// Each character block = 8 lines + 1 empty separator
const blockSize = 9

// ANSI color codes for terminal output
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorPurple = "\033[35m"
	colorCyan   = "\033[36m"
	colorWhite  = "\033[37m"
)

// Color mapping - maps color names to their ANSI codes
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
		return colorReset
	}
}

// Function to load banner file into memory
func loadBanner(filename string) ([]string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	return strings.Split(string(data), "\n"), nil
}

// Function to get ASCII-art lines for a character
func getCharArt(char rune, bannerLines []string) []string {
	index := (int(char) - asciiStart) * blockSize
	return bannerLines[index : index+charHeight]
}

// Function to build a word with colored substring (returns string instead of printing)
func buildWordWithColor(word string, bannerLines []string, colorCode string, substring string) string {
	var result strings.Builder

	if substring == "" {
		for i := 0; i < charHeight; i++ {
			for _, char := range word {
				if char < 32 || char > 126 {
					continue
				}
				charArt := getCharArt(char, bannerLines)
				result.WriteString(colorCode + charArt[i] + colorReset)
			}
			result.WriteString("\n")
		}
		return result.String()
	}

	lowerWord := strings.ToLower(word)
	lowerSubstring := strings.ToLower(substring)

	type colorRange struct {
		start int
		end   int
	}
	var colorRanges []colorRange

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

	for i := 0; i < charHeight; i++ {
		inColor := false

		for j, char := range word {
			if char < 32 || char > 126 {
				continue
			}

			shouldColor := false
			for _, cr := range colorRanges {
				if j >= cr.start && j < cr.end {
					shouldColor = true
					break
				}
			}

			charArt := getCharArt(char, bannerLines)

			if shouldColor {
				if !inColor {
					result.WriteString(colorCode)
					inColor = true
				}
				result.WriteString(charArt[i])
			} else {
				if inColor {
					result.WriteString(colorReset)
					inColor = false
				}
				result.WriteString(charArt[i])
			}
		}
		if inColor {
			result.WriteString(colorReset)
		}
		result.WriteString("\n")
	}
	return result.String()
}

// Function to build one word in ASCII-art (no color)
func buildWord(word string, bannerLines []string) string {
	var result strings.Builder
	for i := 0; i < charHeight; i++ {
		for _, char := range word {
			if char < 32 || char > 126 {
				continue
			}
			charArt := getCharArt(char, bannerLines)
			result.WriteString(charArt[i])
		}
		result.WriteString("\n")
	}
	return result.String()
}

// Function to print one word with colored substring
func printWordWithColor(word string, bannerLines []string, colorCode string, substring string) {
	fmt.Print(buildWordWithColor(word, bannerLines, colorCode, substring))
}

// Function to print one word in ASCII-art (no color)
func printWord(word string, bannerLines []string) {
	fmt.Print(buildWord(word, bannerLines))
}

// Function to write result to file
func writeToFile(filename string, content string) error {
	return os.WriteFile(filename, []byte(content), 0644)
}

// ========== MAIN FUNCTION - PROGRAM STARTS HERE ==========
func main() {
	// Validate command line arguments - need at least 1 argument
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run . [STRING] [BANNER]")
		fmt.Println("Example: go run . \"Hello\" standard")
		fmt.Println("Example: go run . --color=red kit \"a king kitten have kit\"")
		fmt.Println("Example: go run . --output=result.txt \"Hello World\"")
		return
	}

	// Check if first argument is --color flag
	if strings.HasPrefix(os.Args[1], "--color=") {
		// Parse color arguments
		colorPart := strings.TrimPrefix(os.Args[1], "--color=")
		colorCode := getColorCode(colorPart)

		// Default values
		bannerFile := "standard.txt"
		substring := ""
		text := ""

		// Check remaining arguments
		args := os.Args[2:]

		if len(args) >= 2 && !strings.HasPrefix(args[0], "--") && !strings.HasPrefix(args[1], "--") {
			// Pattern: --color=red substring "text" [banner]
			substring = args[0]
			text = args[1]
			if len(args) >= 3 {
				switch args[2] {
				case "standard", "shadow", "thinkertoy":
					bannerFile = args[2] + ".txt"
				}
			}
		} else if len(args) >= 1 && !strings.HasPrefix(args[0], "--") {
			// Pattern: --color=red "text" [banner]
			text = args[0]
			if len(args) >= 2 {
				switch args[1] {
				case "standard", "shadow", "thinkertoy":
					bannerFile = args[1] + ".txt"
				}
			}
		} else {
			fmt.Println("Usage: go run . --color=<color> [substring] \"text\" [banner]")
			fmt.Println("Example: go run . --color=red kit \"a king kitten have kit\" standard")
			return
		}

		// Load banner file
		bannerLines, err := loadBanner(bannerFile)
		if err != nil {
			fmt.Println("Error loading banner:", err)
			return
		}

		// Process text with newlines
		words := strings.Split(text, "\\n")
		for i, word := range words {
			if i > 0 {
				fmt.Println()
			}
			if word == "" {
				continue
			}
			printWordWithColor(word, bannerLines, colorCode, substring)
		}
		return
	}

	// Check if first argument is --output flag
	if strings.HasPrefix(os.Args[1], "--output=") {
		outputFile := strings.TrimPrefix(os.Args[1], "--output=")

		if !strings.HasSuffix(outputFile, ".txt") {
			fmt.Println("Error: Output file must have .txt extension")
			fmt.Println("Usage: go run . --output=<fileName.txt> \"text\" [banner]")
			return
		}

		// Default banner
		bannerFile := "standard.txt"
		text := ""

		// Parse remaining arguments
		args := os.Args[2:]

		if len(args) >= 1 {
			text = args[0]
			if len(args) >= 2 {
				switch args[1] {
				case "standard", "shadow", "thinkertoy":
					bannerFile = args[1] + ".txt"
				}
			}
		} else {
			fmt.Println("Usage: go run . --output=<fileName.txt> \"text\" [banner]")
			fmt.Println("Example: go run . --output=result.txt \"Hello World\" standard")
			return
		}

		// Load banner file
		bannerLines, err := loadBanner(bannerFile)
		if err != nil {
			fmt.Println("Error loading banner:", err)
			return
		}

		// Process text
		words := strings.Split(text, "\\n")
		var outputContent strings.Builder

		for i, word := range words {
			if i > 0 {
				outputContent.WriteString("\n")
			}
			if word == "" {
				continue
			}
			outputContent.WriteString(buildWord(word, bannerLines))
		}

		// Write to file
		err = writeToFile(outputFile, outputContent.String())
		if err != nil {
			fmt.Println("Error writing to file:", err)
			return
		}
		fmt.Printf("Success! Output written to %s\n", outputFile)
		return
	}

	// ORIGINAL FORMAT: go run . [STRING] [BANNER]
	// The second argument (if present) is the banner name

	// Get the text to display (first argument)
	input := os.Args[1]

	// Default banner is standard
	bannerFile := "standard.txt"

	// Check if a second argument was provided (banner name)
	if len(os.Args) >= 3 {
		switch os.Args[2] {
		case "standard":
			bannerFile = "standard.txt"
		case "shadow":
			bannerFile = "shadow.txt"
		case "thinkertoy":
			bannerFile = "thinkertoy.txt"
		default:
			// If invalid banner, show usage
			fmt.Println("Usage: go run . [STRING] [BANNER]")
			fmt.Println("Available banners: standard, shadow, thinkertoy")
			return
		}
	}

	// Load the banner file
	bannerLines, err := loadBanner(bannerFile)
	if err != nil {
		fmt.Println("Error loading banner:", err)
		fmt.Println("Make sure the banner file exists in the current directory")
		return
	}

	// Handle newlines in input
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
