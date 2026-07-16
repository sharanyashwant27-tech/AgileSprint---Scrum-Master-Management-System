package websocket

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	gorillaws "github.com/gorilla/websocket"
)

type Event struct {
	Type      string `json:"type"`
	ProjectID uint   `json:"project_id,omitempty"`
	UserID    uint   `json:"user_id,omitempty"`
	Payload   any    `json:"payload,omitempty"`
}

type Hub struct {
	mu      sync.RWMutex
	clients map[*client]struct{}
}

type client struct {
	conn      *gorillaws.Conn
	userID    uint
	projectID uint
	send      chan []byte
}

func NewHub() *Hub {
	return &Hub{clients: make(map[*client]struct{})}
}

var upgrader = gorillaws.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func (h *Hub) Broadcast(ev Event) {
	b, err := json.Marshal(ev)
	if err != nil {
		return
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients {
		if ev.ProjectID == 0 || c.projectID == 0 || c.projectID == ev.ProjectID {
			select {
			case c.send <- b:
			default:
			}
		}
	}
}

// SendToUser pushes an event to all sockets owned by a specific user.
func (h *Hub) SendToUser(userID uint, ev Event) {
	if userID == 0 {
		return
	}
	ev.UserID = userID
	b, err := json.Marshal(ev)
	if err != nil {
		return
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients {
		if c.userID == userID {
			select {
			case c.send <- b:
			default:
			}
		}
	}
}

func (h *Hub) Handle(c *gin.Context, userID uint) {
	projectID := uint(0)
	if v := c.Query("project_id"); v != "" {
		var n uint64
		for _, ch := range v {
			if ch < '0' || ch > '9' {
				break
			}
			n = n*10 + uint64(ch-'0')
		}
		projectID = uint(n)
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("ws upgrade: %v", err)
		return
	}
	cl := &client{
		conn:      conn,
		userID:    userID,
		projectID: projectID,
		send:      make(chan []byte, 32),
	}
	h.mu.Lock()
	h.clients[cl] = struct{}{}
	h.mu.Unlock()

	go cl.writePump()
	cl.readPump(func() {
		h.mu.Lock()
		delete(h.clients, cl)
		h.mu.Unlock()
		_ = conn.Close()
	})
}

func (c *client) writePump() {
	for msg := range c.send {
		if err := c.conn.WriteMessage(gorillaws.TextMessage, msg); err != nil {
			break
		}
	}
}

func (c *client) readPump(onClose func()) {
	defer onClose()
	for {
		if _, _, err := c.conn.ReadMessage(); err != nil {
			close(c.send)
			return
		}
	}
}
