package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"time"
)

func main() {

	host := "127.0.0.1:5038"
	user := "gouser"
	pass := "gouserpass"

	conn, err := net.Dial("tcp", host)
	if err != nil {
		log.Fatal("Connection error:", err)
	}
	defer conn.Close()

	login := fmt.Sprintf("Action: Login\r\nUsername: %s\r\nSecret: %s\r\nEvents: on\r\n\r\n", user, pass)

	_, err = conn.Write([]byte(login))
	if err != nil {
		log.Fatal("Login send error:", err)
	}

	fmt.Println("Connected to Asterisk AMI. Waiting for events...")

	file, err := os.OpenFile("asterisk_events.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal("File error:", err)
	}
	defer file.Close()

	reader := bufio.NewReader(conn)

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			log.Println("Read error:", err)
			continue
		}

		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		timestamp := time.Now().Format("2006-01-02 15:04:05")

		entry := fmt.Sprintf("[%s] %s\n", timestamp, line)

		fmt.Print(entry)
		file.WriteString(entry)

		if strings.Contains(line, "Event: Cdr") {
			fmt.Println(">>> CDR EVENT RECEIVED!")
		}
	}
}
