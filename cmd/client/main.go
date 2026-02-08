package main

import (
	"io"
	"log"
	"net"

	"github.com/hashicorp/yamux"
)

func main() {
	// Configuration
	serverAddress := "localhost:9000" // The Bridge
	localService  := "localhost:3000" // Your App (Python/Go/React)

	log.Printf("Connecting to Tunnel Server at %s...", serverAddress)

	conn, err := net.Dial("tcp", serverAddress)
	if err != nil {
		log.Fatalln("Failed to connect to server:", err)
	}

	session, err := yamux.Client(conn, nil)
	if err != nil {
		log.Fatalln("Failed to create yamux session:", err)
	}
	log.Println("Connected! Waiting for traffic...")

	for {
		stream, err := session.Accept()
		if err != nil {
			log.Fatalln("Session ended:", err)
		}

		log.Println("Server requested a connection. Bridging to local app...")

		go func(serverStream net.Conn) {
			defer serverStream.Close()

			localConn, err := net.Dial("tcp", localService)
			if err != nil {
				log.Println("Failed to connect to local service:", err)
				return
			}
			defer localConn.Close()

			done := make(chan struct{})

			go func() {
				io.Copy(localConn, serverStream)
				done <- struct{}{}
			}()

			io.Copy(serverStream, localConn)
			<-done
		}(stream)
	}
}
