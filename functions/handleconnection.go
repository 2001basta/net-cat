package netcat

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"
)

func HandleConnection(conn net.Conn) {
	defer DeleteClients(conn)

	welcomeMessage, err := ReadWelcomeMessage()
	if err != nil {
		conn.Write([]byte("Error reading welcome message.\n"))
		return
	}
	conn.Write([]byte(welcomeMessage))

	name, err := CheckName(conn)
	if err != nil {
		fmt.Println(err)
		return
	}

	mu.Lock()
	color := colors[colorIndex%len(colors)]
	colorIndex++
	clients[conn] = name
	clientColors[conn] = color
	mu.Unlock()

	Broadcast(fmt.Sprintf("%s has joined the chat...\n", name), color, conn)
	SendAllMessages(messages, conn)

	for {
		forma := fmt.Sprintf("[%s][%s]: ", time.Now().Format("2006-01-02 15:04:05"), name)
		conn.Write([]byte(forma))
		message, err := bufio.NewReader(conn).ReadString('\n')
		if err != nil {
			fmt.Printf("Client [%s] disconnected\n", name)
			return
		}

		message = strings.TrimSpace(message)
		if message != "" && CheckInput([]byte(message)) {
			formattedMessage := forma + message + "\n"
			mu.Lock()
			messages = append(messages, clientColors[conn]+formattedMessage+reset)
			mu.Unlock()
			Broadcast(clientColors[conn]+formattedMessage+reset, clientColors[conn], conn)
		}
	}
}
