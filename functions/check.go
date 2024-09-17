package netcat

import (
	"bufio"
	"net"
	"strings"
)

func CheckName(conn net.Conn) (string, error) {
	name, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		return "", err
	}
	name = strings.TrimSpace(name)

	for name == "" || !CheckInput([]byte(name)) || len(name) >= 20 {
		conn.Write([]byte(ErrorName))
		conn.Write([]byte("[ENTER YOUR NAME]: "))

		name, err = bufio.NewReader(conn).ReadString('\n')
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
