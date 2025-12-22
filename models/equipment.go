package models

import "time"

// Equipment représente un équipement de sécurité incendie
type Equipment struct {
	ID                    int       `json:"id"`
	SerialNumber          string    `json:"serial_number"`
	Type                  string    `json:"type"`
	Model                 string    `json:"model"`
	Location              string    `json:"location"`
	PurchaseDate          time.Time `json:"purchase_date"`
	Status                string    `json:"status"`
	NextRevisionDate      time.Time `json:"next_revision_date"`
	RevisionFrequencyDays int       `json:"revision_frequency_days"`
	CreatedAt             time.Time `json:"created_at"`
}

// EquipmentMovement représente un mouvement d'équipement
type EquipmentMovement struct {
	ID           int       `json:"id"`
	EquipmentID  int       `json:"equipment_id"`
	MovementType string    `json:"movement_type"`
	FromLocation string    `json:"from_location"`
	ToLocation   string    `json:"to_location"`
	Date         time.Time `json:"date"`
	Notes        string    `json:"notes"`
	UserID       int       `json:"user_id"`
}

// EquipmentMaintenance représente une opération de maintenance
type EquipmentMaintenance struct {
	ID              int       `json:"id"`
	EquipmentID     int       `json:"equipment_id"`
	MaintenanceDate time.Time `json:"maintenance_date"`
	MaintenanceType string    `json:"maintenance_type"`
	Technician      string    `json:"technician"`
	Notes           string    `json:"notes"`
	NextDate        time.Time `json:"next_date"`
}
