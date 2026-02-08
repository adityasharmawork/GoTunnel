package main

import (
	"io"
	"log"
	"net"

	"github.com/hashicorp/yamux"
)

func main() {
	tunnelListener, err := net.Listen("tcp", ":9000")
	if err != nil {
		log.Fatalln("Unable to start tunnel listener:", err)
	}
	log.Println("Tunnel Server listening for agents on port :9000")

	conn, err := tunnelListener.Accept()
	if err != nil {
		log.Fatalln("Failed to accept tunnel connection:", err)
	}
	log.Println("New Agent Connected! Establishing Multiplexing...")

	session, err := yamux.Server(conn, nil)
	if err != nil {
		log.Fatalln("Failed to start yamux session:", err)
	}

	publicListener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatalln("Unable to start public listener:", err)
	}
	log.Println("Public Server listening for web traffic on port :8080")

	for {
		publicConn, err := publicListener.Accept()
		if err != nil {
			log.Println("Public connection error:", err)
			continue
		}

		go func(pConn net.Conn) {
			log.Println("New public user connected. Opening bridge...")
			defer pConn.Close()
			stream, err := session.Open()
			if err != nil {
				log.Println("Failed to open stream to agent:", err)
				return
			}
			defer stream.Close()

			done := make(chan struct{})

			go func() {
				io.Copy(pConn, stream) // Writer, Reader
				done <- struct{}{}
			}()
			
			io.Copy(stream, pConn) // Writer, Reader
			<-done
			log.Println("Session complete. Connection closed.")
		}(publicConn)
	}
}