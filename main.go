package main

import (
	"flag"
	"fmt"
	"os"

	netcat "netcat/functions"
)

func main() {
	defaultPort := "8989"
	var (
		clientMode = flag.Bool("client", false, "Run in client mode")
		address    = flag.String("address", "", "Server address (for client only)")
	)

	if len(os.Args) > 2 {
		fmt.Println("\033[31m[USAGE]: ./TCPChat $port\033[31m")
		return
	}
	if len(os.Args) == 2 {
		defaultPort = os.Args[1]
	}
	if *clientMode {
		if *address == "" {
			fmt.Println("Error: Client address is required.")
			return
		}
		netcat.StartClient(*address, defaultPort)
	} else {
		netcat.StartServer(defaultPort)
	}
}
