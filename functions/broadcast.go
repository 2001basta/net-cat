package netcat

import (
	"fmt"
	"net"
	"time"
)

func Broadcast(message, color string, sender net.Conn) {
	mu.Lock()
	defer mu.Unlock()

	for conn, name := range clients {
		if conn != sender {
			conn.Write([]byte(color + "\n" + message + reset))
			forma := fmt.Sprintf("[%s][%s]: ", time.Now().Format("2006-01-02 15:04:05"), name)
			conn.Write([]byte(forma))
		}
	}
}

func SendAllMessages(message []string, conn net.Conn) {
	mu.Lock()
	defer mu.Unlock()
	for _, msg := range messages {
		_, err := conn.Write([]byte(msg))
		if err != nil {
			return
		}
	}
	conn.Write([]byte("You joined the chat...\n"))
}
