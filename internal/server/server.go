package server

import (
	"fmt"
	"net"
	"tcpserver/config"
)

type Server struct {
	listener                net.Listener
	clientConnectionHandler func(net.Conn)
}

func (server *Server) StopServer() error {
	return server.listener.Close()
}

func StartServer(cfg *config.MainConfig, clientConnectionHandler func(net.Conn)) (Server, error) {
	listener, err := net.Listen("tcp", cfg.ServerPort)
	if err != nil {
		fmt.Println("Error starting server:", err)
		return Server{}, err
	}

	fmt.Println("Server started on port 8080...")

	server := Server{
		listener:                listener,
		clientConnectionHandler: clientConnectionHandler,
	}

	go serverListening(server)

	return server, nil
}

func serverListening(server Server) {
	for {
		conn, err := server.listener.Accept()
		if err != nil {
			fmt.Println("Error accepting:", err)
			continue
		}

		fmt.Println("Client connected:", conn.RemoteAddr())

		go server.clientConnectionHandler(conn)
	}
}
