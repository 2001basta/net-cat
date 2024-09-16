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

	for name == "" || !CheckInput([]byte(name)) || len(name) >= 20 {
		conn.Write([]byte(red + "Error: The name you provided is invalid.\n" +
			"1. Name cannot be empty.\n" +
			"2. Name contains invalid characters. Please ensure it only includes allowed characters.\n" +
			"3. Name must be less than 20 characters long.\n" +
			"Please reconnect and provide a valid name according to these rules.\n" + reset))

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
