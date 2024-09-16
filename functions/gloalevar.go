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
)

// List of colors for clients
var colors = []string{
	green, yellow, blue, magenta, cyan,
	gray, brightGreen, brightYellow, brightBlue, brightMagenta,
}

var (
	mu           sync.Mutex
	clients      = make(map[net.Conn]string)
	clientColors = make(map[net.Conn]string)
	messages     = []string{}
	colorIndex   = 0
)
