package models

import "time"

// Invite lets one person sign up through its link without waiting for approval.
type Invite struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"-"`
}
