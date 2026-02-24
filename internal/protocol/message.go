package protocol

import "encoding/json"

type MessageType string

const (
	TypeAuth       MessageType = "auth"
	TypeAuthResult MessageType = "auth_result"
	TypeChat       MessageType = "chat"
	TypeUserJoin   MessageType = "user_join"
	TypeUserLeave  MessageType = "user_leave"
	TypeUserList   MessageType = "user_list"
	TypeFileStart  MessageType = "file_start"
	TypeFileChunk  MessageType = "file_chunk"
	TypeFileEnd    MessageType = "file_end"
	TypeFileAccept MessageType = "file_accept"
	TypePresence   MessageType = "presence"
)

type Message struct {
	Type MessageType     `json:"type"`
	Data json.RawMessage `json:"data"`
}

type AuthMessage struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type AuthResultMessage struct {
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
}

type ChatMessage struct {
	Username string `json:"username"`
	Content  string `json:"content"`
	Time     string `json:"time"`
}

type UserJoinMessage struct {
	Username string `json:"username"`
}

type UserLeaveMessage struct {
	Username string `json:"username"`
}

type UserListMessage struct {
	Users []string `json:"users"`
}

type FileStartMessage struct {
	Filename string `json:"filename"`
	Size     int64  `json:"size"`
	From     string `json:"from"`
	FileID   string `json:"file_id"`
}

type FileChunkMessage struct {
	FileID  string `json:"file_id"`
	ChunkID int    `json:"chunk_id"`
	Data    []byte `json:"data"`
}

type FileEndMessage struct {
	FileID string `json:"file_id"`
}

type FileAcceptMessage struct {
	FileID string `json:"file_id"`
	Accept bool   `json:"accept"`
}

type PresenceMessage struct {
	Username string `json:"username"`
	Online   bool   `json:"online"`
}

func Encode(msgType MessageType, data any) ([]byte, error) {
	dataBytes, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	msg := Message{Type: msgType, Data: dataBytes}
	return json.Marshal(msg)
}

func Decode(raw []byte) (*Message, error) {
	var msg Message
	if err := json.Unmarshal(raw, &msg); err != nil {
		return nil, err
	}
	return &msg, nil
}
