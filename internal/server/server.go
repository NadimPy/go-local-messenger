package server

import (
	"bufio"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"sync"
	"time"

	"local-messenger/internal/protocol"
)

type Client struct {
	Conn     net.Conn
	Username string
	Writer   *bufio.Writer
}

type Server struct {
	Listener net.Listener
	Clients  map[string]*Client
	Mutex    sync.RWMutex
	Password string
}

func NewServer(addr, password string) (*Server, error) {
	cert, err := tls.LoadX509KeyPair("certs/server.crt", "certs/server.key")
	if err != nil {
		return nil, fmt.Errorf("failed to load cert: %w", err)
	}

	config := &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
	}

	listener, err := tls.Listen("tcp", addr, config)
	if err != nil {
		return nil, fmt.Errorf("failed to listen: %w", err)
	}

	return &Server{
		Listener: listener,
		Clients:  make(map[string]*Client),
		Password: password,
	}, nil
}

func (s *Server) Start() error {
	log.Printf("Server listening on %s", s.Listener.Addr())
	log.Printf("Shared password required for authentication")

	for {
		conn, err := s.Listener.Accept()
		if err != nil {
			return err
		}
		go s.handleConnection(conn)
	}
}

func (s *Server) handleConnection(conn net.Conn) {
	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)

	client := &Client{
		Conn:   conn,
		Writer: writer,
	}

	defer func() {
		if client.Username != "" {
			s.removeClient(client.Username)
			s.broadcastUserLeave(client.Username)
		}
		conn.Close()
	}()

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return
		}

		var msg protocol.Message
		if err := json.Unmarshal([]byte(line), &msg); err != nil {
			continue
		}

		s.handleMessage(client, &msg, reader)
	}
}

func (s *Server) handleMessage(client *Client, msg *protocol.Message, reader *bufio.Reader) {
	switch msg.Type {
	case protocol.TypeAuth:
		var auth protocol.AuthMessage
		if err := json.Unmarshal(msg.Data, &auth); err != nil {
			return
		}
		s.handleAuth(client, &auth)

	case protocol.TypeChat:
		var chat protocol.ChatMessage
		if err := json.Unmarshal(msg.Data, &chat); err != nil {
			return
		}
		chat.Time = time.Now().Format("15:04:05")
		s.broadcastChat(&chat)

	case protocol.TypeFileStart:
		var fs protocol.FileStartMessage
		if err := json.Unmarshal(msg.Data, &fs); err != nil {
			return
		}
		fs.From = client.Username
		s.broadcast(protocol.TypeFileStart, &fs)

	case protocol.TypeFileChunk:
		var fc protocol.FileChunkMessage
		if err := json.Unmarshal(msg.Data, &fc); err != nil {
			return
		}
		s.broadcastRaw(msg)

	case protocol.TypeFileEnd:
		var fe protocol.FileEndMessage
		if err := json.Unmarshal(msg.Data, &fe); err != nil {
			return
		}
		s.broadcast(protocol.TypeFileEnd, &fe)

	case protocol.TypeFileAccept:
		var fa protocol.FileAcceptMessage
		if err := json.Unmarshal(msg.Data, &fa); err != nil {
			return
		}
		s.broadcast(protocol.TypeFileAccept, &fa)
	}
}

func (s *Server) handleAuth(client *Client, auth *protocol.AuthMessage) {
	result := &protocol.AuthResultMessage{}

	if auth.Password != s.Password {
		result.Success = false
		result.Error = "invalid password"
		s.send(client, protocol.TypeAuthResult, result)
		return
	}

	s.Mutex.Lock()
	if _, exists := s.Clients[auth.Username]; exists {
		result.Success = false
		result.Error = "username already taken"
		s.Mutex.Unlock()
		s.send(client, protocol.TypeAuthResult, result)
		return
	}

	client.Username = auth.Username
	s.Clients[auth.Username] = client
	s.Mutex.Unlock()

	result.Success = true
	s.send(client, protocol.TypeAuthResult, result)

	s.sendUserList(client)
	s.broadcastUserJoin(auth.Username)
}

func (s *Server) sendUserList(client *Client) {
	s.Mutex.RLock()
	users := make([]string, 0, len(s.Clients))
	for u := range s.Clients {
		users = append(users, u)
	}
	s.Mutex.RUnlock()

	s.send(client, protocol.TypeUserList, &protocol.UserListMessage{Users: users})
}

func (s *Server) broadcastUserJoin(username string) {
	s.broadcast(protocol.TypeUserJoin, &protocol.UserJoinMessage{Username: username})
}

func (s *Server) broadcastUserLeave(username string) {
	s.broadcast(protocol.TypeUserLeave, &protocol.UserLeaveMessage{Username: username})
}

func (s *Server) broadcastChat(chat *protocol.ChatMessage) {
	s.broadcast(protocol.TypeChat, chat)
}

func (s *Server) broadcast(msgType protocol.MessageType, data any) {
	dataBytes, _ := json.Marshal(data)
	msg := protocol.Message{Type: msgType, Data: dataBytes}
	raw, _ := json.Marshal(msg)

	s.Mutex.RLock()
	defer s.Mutex.RUnlock()

	for _, client := range s.Clients {
		client.Writer.WriteString(string(raw) + "\n")
		client.Writer.Flush()
	}
}

func (s *Server) broadcastRaw(msg *protocol.Message) {
	raw, _ := json.Marshal(msg)

	s.Mutex.RLock()
	defer s.Mutex.RUnlock()

	for _, client := range s.Clients {
		client.Writer.WriteString(string(raw) + "\n")
		client.Writer.Flush()
	}
}

func (s *Server) send(client *Client, msgType protocol.MessageType, data any) {
	dataBytes, _ := json.Marshal(data)
	msg := protocol.Message{Type: msgType, Data: dataBytes}
	raw, _ := json.Marshal(msg)
	client.Writer.WriteString(string(raw) + "\n")
	client.Writer.Flush()
}

func (s *Server) removeClient(username string) {
	s.Mutex.Lock()
	delete(s.Clients, username)
	s.Mutex.Unlock()
}
