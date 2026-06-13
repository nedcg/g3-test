package core

import "time"

// User represents a user in the system. Zero dependencies.
type User struct {
	ID        string
	Email     string
	Password  string // Hashed
	CreatedAt time.Time
}
