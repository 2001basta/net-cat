package netcat

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

func HandleConnection(conn net.Conn) {
	defer DeleteClients(conn)

	data, err := os.ReadFile("welcome.txt")
	if err != nil {
		return
	}
	conn.Write([]byte(data))

	name, err := CheckName(conn)
	if err != nil {
		return
	}

	mu.Lock()
	color := colors[colorIndex%len(colors)]
	colorIndex++
	clients[conn] = name
	clientColors[conn] = color
	mu.Unlock()
	
	Broadcast(name+" has joined the chat...\n", color, conn)
	SendAllMessages(messages, conn)
	
	for {
		mu.Lock()
		forma := fmt.Sprintf("[%s][%s]: ", time.Now().Format("2006-01-02 15:04:05"), name)
		conn.Write([]byte(forma))
		mu.Unlock()
		message, err := bufio.NewReader(conn).ReadString('\n')
		if err != nil {
			return
		}

		message = strings.TrimSpace(message)
		if message != "" && CheckInput([]byte(message)) && len(message) <= 200 {
			formattedMessage := forma + message + "\n"
			mu.Lock()
			messages = append(messages, clientColors[conn]+formattedMessage+reset)
			mu.Unlock()
			Broadcast(clientColors[conn]+formattedMessage+reset, clientColors[conn], conn)
		} else {
			conn.Write([]byte(ErrorMessage))
		}
	}
}
