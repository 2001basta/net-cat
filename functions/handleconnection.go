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
			fmt.Printf(yellow + "Client [%s] disconnected\n" + yellow, name)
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
			conn.Write([]byte(red + "Error: The message you provided is invalid.\n" +
				"1. Message cannot be empty.\n" +
				"2. Message contains invalid characters. Please ensure it only includes allowed characters.\n" +
				"3. Message must be less than 100 characters long.\n" + reset))
		}
	}
}
