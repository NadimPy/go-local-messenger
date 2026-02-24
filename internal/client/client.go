package client

import (
	"bufio"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"sync"
	"time"

	"local-messenger/internal/protocol"
)

type MessageHandler func(msg *protocol.Message)

type Client struct {
	Conn       net.Conn
	Reader     *bufio.Reader
	Writer     *bufio.Writer
	Username   string
	Connected  bool
	Handlers   []MessageHandler
	Mutex      sync.Mutex
	OnConnect  func()
	OnDisconnect func()
}

func NewClient() *Client {
	return &Client{
		Handlers: make([]MessageHandler, 0),
	}
}

func (c *Client) Connect(addr, username, password string) error {
	certPEM, err := os.ReadFile("certs/server.crt")
	config := &tls.Config{}
	if err == nil {
		roots := tls.NewCertPool()
		roots.AppendCertsFromPEM(certPEM)
		config.RootCAs = roots
	} else {
		config.InsecureSkipVerify = true
	}

	conn, err := tls.Dial("tcp", addr, config)
	if err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}

	c.Conn = conn
	c.Reader = bufio.NewReader(conn)
	c.Writer = bufio.NewWriter(conn)
	c.Username = username

	authMsg, _ := protocol.Encode(protocol.TypeAuth, &protocol.AuthMessage{
		Username: username,
		Password: password,
	})
	c.Writer.WriteString(string(authMsg) + "\n")
	c.Writer.Flush()

	line, err := c.Reader.ReadString('\n')
	if err != nil {
		conn.Close()
		return fmt.Errorf("auth failed: %w", err)
	}

	var msg protocol.Message
	if err := json.Unmarshal([]byte(line), &msg); err != nil {
		conn.Close()
		return fmt.Errorf("invalid response: %w", err)
	}

	if msg.Type == protocol.TypeAuthResult {
		var result protocol.AuthResultMessage
		json.Unmarshal(msg.Data, &result)
		if !result.Success {
			conn.Close()
			return fmt.Errorf("auth rejected: %s", result.Error)
		}
	}

	c.Connected = true
	if c.OnConnect != nil {
		c.OnConnect()
	}

	go c.readLoop()

	return nil
}

func (c *Client) readLoop() {
	for {
		line, err := c.Reader.ReadString('\n')
		if err != nil {
			c.Connected = false
			if c.OnDisconnect != nil {
				c.OnDisconnect()
			}
			return
		}

		var msg protocol.Message
		if err := json.Unmarshal([]byte(line), &msg); err != nil {
			continue
		}

		c.Mutex.Lock()
		handlers := make([]MessageHandler, len(c.Handlers))
		copy(handlers, c.Handlers)
		c.Mutex.Unlock()

		for _, h := range handlers {
			h(&msg)
		}
	}
}

func (c *Client) AddHandler(handler MessageHandler) {
	c.Mutex.Lock()
	c.Handlers = append(c.Handlers, handler)
	c.Mutex.Unlock()
}

func (c *Client) SendChat(content string) error {
	msg, _ := protocol.Encode(protocol.TypeChat, &protocol.ChatMessage{
		Username: c.Username,
		Content:  content,
		Time:     time.Now().Format("15:04:05"),
	})
	return c.sendRaw(msg)
}

func (c *Client) SendFileStart(filename string, size int64, fileID string) error {
	msg, _ := protocol.Encode(protocol.TypeFileStart, &protocol.FileStartMessage{
		Filename: filename,
		Size:     size,
		From:     c.Username,
		FileID:   fileID,
	})
	return c.sendRaw(msg)
}

func (c *Client) SendFileChunk(fileID string, chunkID int, data []byte) error {
	msg, _ := protocol.Encode(protocol.TypeFileChunk, &protocol.FileChunkMessage{
		FileID:  fileID,
		ChunkID: chunkID,
		Data:    data,
	})
	return c.sendRaw(msg)
}

func (c *Client) SendFileEnd(fileID string) error {
	msg, _ := protocol.Encode(protocol.TypeFileEnd, &protocol.FileEndMessage{
		FileID: fileID,
	})
	return c.sendRaw(msg)
}

func (c *Client) SendFileAccept(fileID string, accept bool) error {
	msg, _ := protocol.Encode(protocol.TypeFileAccept, &protocol.FileAcceptMessage{
		FileID: fileID,
		Accept: accept,
	})
	return c.sendRaw(msg)
}

func (c *Client) sendRaw(data []byte) error {
	c.Mutex.Lock()
	defer c.Mutex.Unlock()
	_, err := c.Writer.WriteString(string(data) + "\n")
	if err != nil {
		return err
	}
	return c.Writer.Flush()
}

func (c *Client) Close() {
	if c.Conn != nil {
		c.Conn.Close()
	}
	c.Connected = false
}
