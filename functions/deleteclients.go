package netcat

import (
	"fmt"
	"net"
)

func DeleteClients(conn net.Conn) {
	conn.Close()
	clientName := clients[conn]
	clientColor := clientColors[conn]
	Broadcast(fmt.Sprintf("%s has left the chat...\n", clientName), clientColor, nil)
	mu.Lock()
	delete(clients, conn)
	delete(clientColors, conn)
	mu.Unlock()
}
