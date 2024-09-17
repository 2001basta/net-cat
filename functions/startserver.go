package netcat

import (
	"fmt"
	"net"
)

func StartServer(port string) {
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer listener.Close()

	fmt.Printf(green+"Listening on the port :%s\n"+green, port)

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}
		mu.Lock()
		if len(clients) >= 10 {
			mu.Unlock()
			conn.Write([]byte(red + "Server is at full capacity. Please try again later.\n" + red))
			conn.Close()
			continue
		}
		mu.Unlock()
		go HandleConnection(conn)
	}
}
