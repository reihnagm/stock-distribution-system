package realtime

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
	"stock-distribution/backend/internal/auth"
)

type Event struct {
	Type    string `json:"type"`
	Data    any    `json:"data"`
	UserID  *uint  `json:"user_id,omitempty"`
	Role    string `json:"role,omitempty"`
	StoreID *uint  `json:"store_id,omitempty"`
}

type client struct {
	conn    *websocket.Conn
	userID  uint
	role    string
	storeID *uint
}

type Hub struct {
	mu      sync.RWMutex
	clients map[*client]struct{}
	secret  string
}

func NewHub(secret string) *Hub { return &Hub{clients: map[*client]struct{}{}, secret: secret} }

var upgrader = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}

func (h *Hub) claims(r *http.Request) (*auth.Claims, error) {
	tokenString := r.URL.Query().Get("token")
	claims := &auth.Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
		return []byte(h.secret), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil || !token.Valid {
		return nil, jwt.ErrTokenInvalidClaims
	}
	return claims, nil
}

func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	claims, err := h.claims(r)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	cl := &client{conn: conn, userID: claims.UserID, role: claims.Role, storeID: claims.StoreID}
	h.mu.Lock()
	h.clients[cl] = struct{}{}
	h.mu.Unlock()
	defer func() {
		h.mu.Lock()
		delete(h.clients, cl)
		h.mu.Unlock()
		_ = conn.Close()
	}()
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			return
		}
	}
}

func allowed(cl *client, event Event) bool {
	if event.UserID != nil && *event.UserID != cl.userID {
		return false
	}
	if event.Role != "" && event.Role != cl.role {
		return false
	}
	if event.StoreID != nil && (cl.storeID == nil || *event.StoreID != *cl.storeID) {
		return false
	}
	return true
}

func (h *Hub) Broadcast(raw []byte) {
	var event Event
	if err := json.Unmarshal(raw, &event); err != nil {
		return
	}
	h.mu.RLock()
	clients := make([]*client, 0, len(h.clients))
	for cl := range h.clients {
		clients = append(clients, cl)
	}
	h.mu.RUnlock()
	for _, cl := range clients {
		if !allowed(cl, event) {
			continue
		}
		if err := cl.conn.WriteMessage(websocket.TextMessage, raw); err != nil {
			log.Printf("ws write: %v", err)
		}
	}
}

type Notifier struct {
	rdb *redis.Client
	hub *Hub
	ctx context.Context
}

func NewNotifier(redisAddr string, hub *Hub) *Notifier {
	n := &Notifier{hub: hub, ctx: context.Background()}
	if redisAddr != "" {
		n.rdb = redis.NewClient(&redis.Options{Addr: redisAddr})
		go n.subscribe()
	}
	return n
}

func (n *Notifier) publish(event Event) {
	b, _ := json.Marshal(event)
	if n.rdb != nil {
		if err := n.rdb.Publish(n.ctx, "stock-events", b).Err(); err == nil {
			return
		}
	}
	n.hub.Broadcast(b)
}

func (n *Notifier) Publish(kind string, data any) { n.publish(Event{Type: kind, Data: data}) }
func (n *Notifier) PublishUser(userID uint, kind string, data any) {
	n.publish(Event{Type: kind, Data: data, UserID: &userID})
}
func (n *Notifier) PublishRole(role, kind string, data any) {
	n.publish(Event{Type: kind, Data: data, Role: role})
}
func (n *Notifier) PublishStore(storeID uint, kind string, data any) {
	n.publish(Event{Type: kind, Data: data, StoreID: &storeID})
}

func (n *Notifier) subscribe() {
	pubsub := n.rdb.Subscribe(n.ctx, "stock-events")
	for msg := range pubsub.Channel() {
		n.hub.Broadcast([]byte(msg.Payload))
	}
}
