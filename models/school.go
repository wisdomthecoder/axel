package models

import "time"

type School struct {
	ID        string    `json:"id" db:"id"`                 // unique hex ID
	Name      string    `json:"name" db:"name"`             // school name
	Subdomain string    `json:"subdomain" db:"subdomain"`   // e.g., abasu.yourapp.com
	Email     string    `json:"email" db:"email"`           // admin contact email
	Phone     string    `json:"phone" db:"phone"`           // contact number
	Address   string    `json:"address" db:"address"`       // optional physical address
	TestLink  string    `json:"test_link" db:"test_link"`   // generated test link
	CreatedAt time.Time `json:"created_at" db:"created_at"` // auto timestamp
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"` // auto timestamp
	IsActive  bool      `json:"is_active" db:"is_active"`   // soft delete or activation flag
}
