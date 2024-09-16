package netcat

import (
	"bufio"
	"os"
	"strings"
)

func ReadWelcomeMessage() (string, error) {
	file, err := os.Open("welcome.txt")
	if err != nil {
		return "", err
	}
	defer file.Close()

	var message strings.Builder
	scanner := bufio.NewScanner(file)
	firstLine := true // Flag to check if it's the first line

	for scanner.Scan() {
		if !firstLine {
			message.WriteString("\n") // Add newline before appending the next line
		}
		message.WriteString(scanner.Text())
		firstLine = false
	}
	return message.String(), nil
}
