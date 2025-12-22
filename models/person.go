package models

import "time"

// Person représente une personne (volontaire, responsable, instructeur)
type Person struct {
	ID        int       `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Role      string    `json:"role"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
}

// Building représente un bâtiment
type Building struct {
	ID           int       `json:"id"`
	Name         string    `json:"name"`
	Address      string    `json:"address"`
	FloorsCount  int       `json:"floors_count"`
	Capacity     int       `json:"capacity"`
	PlanFilePath string    `json:"plan_file_path"`
	CreatedAt    time.Time `json:"created_at"`
}

// BuildingAssignment représente l'affectation d'une personne à un bâtiment
type BuildingAssignment struct {
	ID         int       `json:"id"`
	PersonID   int       `json:"person_id"`
	BuildingID int       `json:"building_id"`
	RoleType   string    `json:"role_type"`
	FloorZone  string    `json:"floor_zone"`
	StartDate  time.Time `json:"start_date"`
	EndDate    time.Time `json:"end_date"`
}
