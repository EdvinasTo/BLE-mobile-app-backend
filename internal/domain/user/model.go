package user

import "time"

type User struct {
	ID           string
	Email        string
	PasswordHash string
	DisplayName  string
	BeaconToken  string
	IsAdmin      bool
	CreatedAt    time.Time
}
