package protocol

import (
	"sync"
	"time"
)

type Message struct {
	From      string
	To        string
	Type      string
	Content   string
	Timestamp time.Time
	Metadata  map[string]string
}

type MessageBus struct {
	mu          sync.RWMutex
	subscribers map[string]chan Message
	bufSize     int
}

func NewMessageBus() *MessageBus {
	return &MessageBus{
		subscribers: make(map[string]chan Message),
		bufSize:     16,
	}
}

func (b *MessageBus) Send(msg Message) {
	b.mu.RLock()
	ch, ok := b.subscribers[msg.To]
	b.mu.RUnlock()

	if ok {
		msg.Timestamp = time.Now()
		select {
		case ch <- msg:
		default:
		}
	}
}

func (b *MessageBus) Receive(agentName string) <-chan Message {
	b.mu.Lock()
	defer b.mu.Unlock()

	if oldCh, exists := b.subscribers[agentName]; exists {
		close(oldCh)
	}

	ch := make(chan Message, b.bufSize)
	b.subscribers[agentName] = ch
	return ch
}

func (b *MessageBus) Broadcast(msg Message) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	msg.Timestamp = time.Now()
	for _, ch := range b.subscribers {
		select {
		case ch <- msg:
		default:
		}
	}
}
