package dpkg

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// RevolveAscii receive a list of arguments and prints the corresponding ascii-art graphical representation with the adequate formatting.
func AsciiGenerator(input, banner string) (string, error) {
	var result string
	input = strings.ReplaceAll(input, "\r\n", "\\n")
	if !ValidInput(input) {
		fmt.Printf("%s: Input must contain readeable ascii characters only\n", input)
		return "", nil
	}
	if !IsValidBanner(banner) {
		return "", nil
	}
	// Get the lines of the banner and generate the asciiMap
	banner = fmt.Sprintf("banners/%s.txt", banner)
	lines, err := GetLines(banner)
	if err != nil {
		return "", err
	}
	lines = lines[1:]
	asciiMap := CreateAsciiMap(lines)

	// prints the ascii representation of the given string
	if len(input) == 0 {
		return "", nil
	}
	if input == "\\n" {
		return "\n", nil
	}
	table := strings.Split(input, "\\n")
	if HaveEmpyStrings(table) {
		i := 1
		for i < len(table) {
			result += "\n"
			i++
		}
	}
	// Print the ascii-art
	for _, elem := range table {
		var asciiLines [][]string
		if elem == "" {
			result += "\n"
			continue
		} else {
			words := strings.Split(elem, " ")
			asciiLines = GetAsciiLines(asciiMap, 0, words, make([][]string, 8))
		}
		result += (PrintAscii(input, 0, asciiLines) + "\n")
	}
	return result, nil
}

// PrintAscii prints the graphical representation of each line of the string
func PrintAscii(option string, line int, asciiLines [][]string) string {
	if line == 8 {
		return ""
	}
	//fmt.Println(strings.Join(asciiLines[line], "      "))
	return (strings.Join(asciiLines[line], "      ") + "\n" + PrintAscii(option, line+1, asciiLines))
}

// GetAsciiLines retrieves the lines corresponding to the ascii representation of a slice of words. The function will return a double  table of string
func GetAsciiLines(asciiMap map[byte][]string, line int, words []string, asciiLines [][]string) [][]string {
	if line == 8 {
		return asciiLines
	}
	if line < 8 {
		var table []string
		for _, word := range words {
			var ascii string
			for j := range word {
				ascii += asciiMap[word[j]][line]
			}
			table = append(table, ascii)
		}
		asciiLines[line] = table
	}
	return GetAsciiLines(asciiMap, line+1, words, asciiLines)
}

// Getline returns a slice of string where each string represent a line of the given filename.
func GetLines(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, nil
}

// CreateAsciiMap generates a map. Keys are all ASCII characters ranging form 32 to 126.
// The values are the graphical represent of each byte.
func CreateAsciiMap(lines []string) map[byte][]string {
	start := 0
	height := 8
	char := byte(32)
	asciiMap := make(map[byte][]string)
	for start < len(lines) {
		asciiMap[char] = lines[start:height]
		start = height + 1
		height = start + 8
		char++
	}
	return asciiMap
}

func HaveEmpyStrings(table []string) bool {
	for _, str := range table {
		if str != "" {
			return false
		}
	}
	return true
}

func IsValidBanner(s string) bool {
	return s == "shadow" || s == "standard" || s == "thinkertoy" || s == "fire"
}

func ValidInput(s string) bool {
	for _, r := range s {
		if r != 10 && (r < 32 || r > 126) {
			return false
		}
	}
	return true
}
