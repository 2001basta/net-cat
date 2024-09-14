package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	defaultPort    = "8989"
	welcomeFile    = "welcome.txt"
	maxConnections = 10
)

var (
	connectionLimiter = make(chan struct{}, maxConnections)
	mu                sync.Mutex
	clients           = make(map[net.Conn]string)
	messages          = []string{}
)

func main() {
	var (
		clientMode = flag.Bool("client", false, "Run in client mode")
		port       = flag.String("port", defaultPort, "Port number (default 8989)")
		address    = flag.String("address", "", "Server address (for client only)")
	)

	flag.Parse()

	if *clientMode {
		if *address == "" {
			fmt.Println("Error: Client address is required.")
			flag.Usage()
			return
		}
		startClient(*address, *port)
	} else {
		startServer(*port)
	}
}


func startServer(port string) {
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

		if len(connectionLimiter) >= maxConnections {
			fmt.Println("\033[91mMaximum connections reached. Rejecting new connection.\033[91m")
			conn.Write([]byte("\033[91mServer is at full capacity. Please try again later.\033[91m\n"))
			conn.Close()
			continue
		}

		connectionLimiter <- struct{}{}
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer func() {
		conn.Close()
		<-connectionLimiter
		broadcast(fmt.Sprintf("%s has left the chat...\n", clients[conn]), nil)
		mu.Lock()
		delete(clients, conn)
		mu.Unlock()
	}()

	welcomeMessage, err := readWelcomeMessage()
	if err != nil {
		conn.Write([]byte("Error reading welcome message.\n"))
		return
	}
	conn.Write([]byte(welcomeMessage))

	nameReader := bufio.NewReader(conn)
	name, _ := nameReader.ReadString('\n')
	name = strings.TrimSpace(name)

	for name == "" || !check([]byte(name)) {
		conn.Write([]byte("Name cannot be empty. Please reconnect and provide a valid name.\n"))
		conn.Write([]byte("[ENTER YOUR NAME]: "))

		nameReader := bufio.NewReader(conn)
		name1, _ := nameReader.ReadString('\n')
		name1 = strings.TrimSpace(name1)
		name = name1
	}

	mu.Lock()
	clients[conn] = name
	mu.Unlock()

	broadcast(fmt.Sprintf("%s has joined the chat...\n", name), conn)
	conn.Write([]byte("You joined the chat...\n"))

	for _, msg := range messages {
		formattedMessage := fmt.Sprintf("%s", msg)

		_, err := conn.Write([]byte(formattedMessage))
		if err != nil {
			log.Printf("Failed to write to connection: %v", err)
		}
	}

	for {
		forma := fmt.Sprintf("[%s][%s]: ", time.Now().Format("2006-01-02 15:04:05"), name)
		conn.Write([]byte(forma))
		message, err := bufio.NewReader(conn).ReadString('\n')
		if err != nil {
			fmt.Printf("Client [%s] disconnected\n", name)
			return
		}

		message = strings.TrimSpace(message)
		if message != "" && check([]byte(message)) {
			formattedMessage := fmt.Sprintf("[%s][%s]: %s\n", time.Now().Format("2006-01-02 15:04:05"), name, message)
			fmt.Print(formattedMessage)
			mu.Lock()
			messages = append(messages, formattedMessage)
			mu.Unlock()
			broadcast(formattedMessage, conn)
		}
	}
}

func broadcast(message string, sender net.Conn) {
	mu.Lock()
	defer mu.Unlock()

	for conn := range clients {
		if conn != sender {
			conn.Write([]byte("\n" + message))
		}
	}
	for conn, name := range clients {
		if conn != sender {
			forma := fmt.Sprintf("[%s][%s]: ", time.Now().Format("2006-01-02 15:04:05"), name)
			conn.Write([]byte(forma))
		}
	}
}

func readWelcomeMessage() (string, error) {
	file, err := os.Open(welcomeFile)
	if err != nil {
		return "", err
	}
	defer file.Close()

	var message strings.Builder
	scanner := bufio.NewScanner(file)
	firstLine := true // Flag to check if it's the first line

	for scanner.Scan() {
		if !firstLine {
			message.WriteString("\n") // Add newline before appending the next line
		}
		message.WriteString(scanner.Text())
		firstLine = false
	}
	return message.String(), nil
}

func startClient(address, port string) {
	conn, err := net.Dial("tcp", fmt.Sprintf("%s:%s", address, port))
	if err != nil {
		fmt.Println("Error connecting to server:", err)
		return
	}
	defer conn.Close()

	fmt.Println("Connected to server")

	for {
		message, err := bufio.NewReader(conn).ReadString('\n')
		if err != nil {
			fmt.Println("Error reading from server:", err)
			return
		}
		fmt.Print(message)
	}
}

func check(s []byte) bool {
	for _, c := range s {
		if !(c >= 32 && c <= 126) && !(c >= 128 && c <= 254) {
			return false
		}
	}
	return true
}
