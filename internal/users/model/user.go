package model

// User is the domain entity for authentication.
type User struct {
    ID       int    `json:"id"`
    Username string `json:"username"`
    Password_hash string `json:"-"` // hashed, never exposed in JSON
}
