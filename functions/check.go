package netcat

import (
	"bufio"
	"net"
	"strings"
)

func CheckName(conn net.Conn) (string, error) {
	nameReader := bufio.NewReader(conn)
	name, err := nameReader.ReadString('\n')
	if err != nil {
		return "", err
	}
	name = strings.TrimSpace(name)

	for name == "" || !CheckInput([]byte(name)) {
		conn.Write([]byte("Name cannot be empty. Please reconnect and provide a valid name.\n"))
		conn.Write([]byte("[ENTER YOUR NAME]: "))

		nameReader := bufio.NewReader(conn)
		name, err = nameReader.ReadString('\n')
		if err != nil {
			return "", err
		}
		name = strings.TrimSpace(name)
	}
	return name, nil
}

func CheckInput(s []byte) bool {
	for _, c := range s {
		if !(c >= 32 && c <= 126) && !(c >= 128 && c <= 254) {
			return false
		}
	}
	return true
}
