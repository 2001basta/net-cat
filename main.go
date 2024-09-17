package main

import (
	"fmt"
	"os"

	netcat "netcat/functions"
)

func main() {
	if len(os.Args) > 2 {
		fmt.Println("\033[31m[USAGE]: ./TCPChat $port\033[31m")
		return
	}
	if len(os.Args) == 2 {
		netcat.DefaultPort = os.Args[1]
	}
	netcat.StartServer(netcat.DefaultPort)
}
