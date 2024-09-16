package netcat

import (
	"fmt"
	"net"
)

func StartServer(port string) {
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		fmt.Println("Error starting server:", err)
		return
	}
	defer listener.Close()

	fmt.Printf("Listening on the port :%s\n", port)

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting connection:", err)
			continue
		}
		mu.Lock()
		if len(clients) >= 10 {
			mu.Unlock()
			fmt.Println(red + "Maximum connections reached. Rejecting new connection." + red)
			conn.Write([]byte(red + "Server is at full capacity. Please try again later.\n" + red))
			conn.Close()
			continue
		}
		mu.Unlock()
		go HandleConnection(conn)
	}
}
