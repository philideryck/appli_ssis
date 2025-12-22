package models

import "time"

// Course représente un cours de formation
type Course struct {
	ID            int       `json:"id"`
	Title         string    `json:"title"`
	Description   string    `json:"description"`
	DurationHours float64   `json:"duration_hours"`
	Type          string    `json:"type"`
	Prerequisites string    `json:"prerequisites"`
	CreatedAt     time.Time `json:"created_at"`
}

// CourseSession représente une session de cours planifiée
type CourseSession struct {
	ID              int       `json:"id"`
	CourseID        int       `json:"course_id"`
	Date            time.Time `json:"date"`
	StartTime       string    `json:"start_time"`
	Location        string    `json:"location"`
	InstructorID    int       `json:"instructor_id"`
	MaxParticipants int       `json:"max_participants"`
	CreatedAt       time.Time `json:"created_at"`
}

// Participant représente un participant à une session de cours
type Participant struct {
	ID                int       `json:"id"`
	SessionID         int       `json:"session_id"`
	PersonID          int       `json:"person_id"`
	AttendanceStatus  string    `json:"attendance_status"`
	CertificationDate time.Time `json:"certification_date"`
	ExpiryDate        time.Time `json:"expiry_date"`
}

// Exercise représente un exercice d'évacuation
type Exercise struct {
	ID                int       `json:"id"`
	Type              string    `json:"type"`
	Date              time.Time `json:"date"`
	BuildingID        int       `json:"building_id"`
	ParticipantsCount int       `json:"participants_count"`
	DurationMinutes   int       `json:"duration_minutes"`
	Notes             string    `json:"notes"`
	SuccessRating     int       `json:"success_rating"`
}
