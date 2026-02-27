package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/heltonmarx/goami/ami"
)

func main() {
	host := "127.0.0.1:5038"
	user := "gouser"
	pass := "gouserpass"

	uuid, _ := ami.GetUUID()

	logFile, err := os.OpenFile("asterisk_events.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal("Could not open log file:", err)
	}
	defer logFile.Close()

	socket, err := ami.NewSocket(host)
	if err != nil {
		log.Fatal("Socket error:", err)
	}

	_, err = ami.Login(socket, user, pass, "system,call,log,verbose,agent,user,config,dtmf,reporting,cdr,dialplan", uuid)
	if err != nil {
		log.Fatal("Login error:", err)
	}
	fmt.Println("Connected to Asterisk AMI. Logging events...")

	for {
		event, err := ami.Events(socket, user, pass)
		if err != nil {
			fmt.Println("Error receiving event:", err)
			continue
		}

		timestamp := time.Now().Format("2006-01-02 15:04:05")
		entry := fmt.Sprintf("[%s] Event: %v\n", timestamp, event)

		fmt.Print(entry)
		if _, err := logFile.WriteString(entry); err != nil {
			log.Println("Error writing to file:", err)
		}

		if event["Event"] == "Cdr" {
			fmt.Println(">>> CDR RECEIVED! Check the log for details.")
		}
	}
}
