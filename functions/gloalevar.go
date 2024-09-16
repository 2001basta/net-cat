package netcat

import (
	"net"
	"sync"
)

// Define color codes
const (
	reset   = "\033[0m"
	black   = "\033[30m"
	red     = "\033[31m"
	green   = "\033[32m"
	yellow  = "\033[33m"
	blue    = "\033[34m"
	magenta = "\033[35m"
	cyan    = "\033[36m"
	white   = "\033[37m"
)

// List of colors for clients
var colors = []string{
	red, green, yellow, blue, magenta, cyan, white,
	black, red + black, white + black,
}

var (
	mu           sync.Mutex
	clients      = make(map[net.Conn]string)
	clientColors = make(map[net.Conn]string)
	messages     = []string{}
	colorIndex   = 0
)
