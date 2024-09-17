package netcat

import (
	"net"
	"sync"
)

// Define color codes
const (
	reset         = "\033[0m"
	black         = "\033[30m"
	red           = "\033[31m"
	green         = "\033[32m"
	yellow        = "\033[33m"
	blue          = "\033[34m"
	magenta       = "\033[35m"
	cyan          = "\033[36m"
	white         = "\033[37m"
	gray          = "\033[37m"
	brightGreen   = "\033[92m"
	brightYellow  = "\033[93m"
	brightBlue    = "\033[94m"
	brightMagenta = "\033[95m"

	ErrorName = red + "Error: The name you provided is invalid.\n" +
		"1. Name cannot be empty.\n" +
		"2. Name contains invalid characters. Please ensure it only includes allowed characters.\n" +
		"3. Name must be less than 20 characters long.\n" +
		"Please reconnect and provide a valid name according to these rules.\n" + reset

	ErrorMessage = red + "Error: The message you provided is invalid.\n" +
		"1. Message cannot be empty.\n" +
		"2. Message contains invalid characters. Please ensure it only includes allowed characters.\n" +
		"3. Message must be less than 200 characters long.\n" + reset
)

// List of colors for clients
var colors = []string{
	green, yellow, /*blue, magenta, cyan,
	gray, brightGreen, brightYellow, brightBlue, brightMagenta,*/
}

var (
	DefaultPort  = "8989"
	mu           sync.Mutex
	clients      = make(map[net.Conn]string)
	clientColors = make(map[net.Conn]string)
	messages     = []string{}
	colorIndex   = 0
)
