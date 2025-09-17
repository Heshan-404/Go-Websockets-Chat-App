package main

import (
	"fmt"
	"io"
	"net/http"

	"golang.org/x/net/websocket"
)

type Server struct {
	conns map[*websocket.Conn]bool
}

func NewServer() *Server {
	return &Server{
		conns: make(map[*websocket.Conn]bool),
	}
}

func (s *Server) handleWebSocket(ws *websocket.Conn) {
	fmt.Println("New Connection From : ", ws.RemoteAddr())

	buf := make([]byte, 1024)
	for {
		n, err := ws.Read(buf)
		if err != nil {
			if err == io.EOF {
				break
			}
			fmt.Println("Read Error : ", err)
			continue
		}
		msg := buf[:n]
		fmt.Println(string(msg))
		if _, err := ws.Write([]byte("Reply for : " + string(msg))); err != nil {
			fmt.Println("Failed to response")
		}
	}
}

func main() {
	server := NewServer()
	http.Handle("/ws", websocket.Handler(server.handleWebSocket))

	err := http.ListenAndServe(":3000", nil)
	if err != nil {
		fmt.Println("Failed to start server")
		return
	}
}
