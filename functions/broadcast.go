package netcat

import (
	"fmt"
	"log"
	"net"
	"time"
)

func Broadcast(message, color string, sender net.Conn) {
	mu.Lock()
	defer mu.Unlock()

	for conn := range clients {
		if conn != sender {
			conn.Write([]byte(color + "\n" + message + reset))
		}
	}
	for conn, name := range clients {
		if conn != sender {
			forma := fmt.Sprintf("[%s][%s]: ", time.Now().Format("2006-01-02 15:04:05"), name)
			conn.Write([]byte(forma))
		}
	}
}

func SendAllMessages(message []string, conn net.Conn) {
	for _, msg := range messages {
		formattedMessage := fmt.Sprintf("%s", msg)

		_, err := conn.Write([]byte(formattedMessage))
		if err != nil {
			log.Printf("Failed to write to connection: %v", err)
		}
	}
	conn.Write([]byte("You joined the chat...\n"))
}
