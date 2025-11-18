package internal

import (
	"sync"

	"github.com/google/uuid"
)

type Room struct {
	ID           string
	Users        map[string]*User
	MaxUsers     int
	CurrentUsers int
	mu           sync.Mutex
}

func NewRoom(maxUsers int) *Room {
	return &Room{
		ID:           uuid.NewString(),
		Users:        make(map[string]*User),
		CurrentUsers: 0,
		MaxUsers:     maxUsers,
	}
}

func (r *Room) AddUserToRoom(u *User) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.Users[u.ID.String()] = u
	r.CurrentUsers++
}

func (r *Room) RemoveUserFromRoom(u *User) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.CurrentUsers--
	delete(r.Users, u.ID.String())
}

func (r *Room) IsFull() bool {

	return r.CurrentUsers >= r.MaxUsers
}
