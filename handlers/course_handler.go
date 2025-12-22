package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/philideryck/appli_ssis/database"
	"github.com/philideryck/appli_ssis/models"
)

// GetCourses retourne la liste de tous les cours
func GetCourses(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query(`
		SELECT id, title, description, duration_hours, type, prerequisites, created_at
		FROM courses
		ORDER BY title
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var courses []models.Course
	for rows.Next() {
		var c models.Course
		var createdAt sql.NullString

		err := rows.Scan(&c.ID, &c.Title, &c.Description, &c.DurationHours,
			&c.Type, &c.Prerequisites, &createdAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if createdAt.Valid {
			c.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt.String)
		}

		courses = append(courses, c)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(courses)
}

// CreateCourse crée un nouveau cours
func CreateCourse(w http.ResponseWriter, r *http.Request) {
	var c models.Course
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := database.DB.Exec(`
		INSERT INTO courses (title, description, duration_hours, type, prerequisites)
		VALUES (?, ?, ?, ?, ?)
	`, c.Title, c.Description, c.DurationHours, c.Type, c.Prerequisites)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	c.ID = int(id)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(c)
}

// GetSessions retourne les sessions de cours planifiées
func GetSessions(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query(`
		SELECT s.id, s.course_id, s.date, s.start_time, s.location, 
		       s.instructor_id, s.max_participants, c.title
		FROM course_sessions s
		JOIN courses c ON s.course_id = c.id
		ORDER BY s.date DESC
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type SessionWithCourse struct {
		models.CourseSession
		CourseTitle string `json:"course_title"`
	}

	var sessions []SessionWithCourse
	for rows.Next() {
		var s SessionWithCourse
		var date sql.NullString
		var instructorID sql.NullInt64

		err := rows.Scan(&s.ID, &s.CourseID, &date, &s.StartTime, &s.Location,
			&instructorID, &s.MaxParticipants, &s.CourseTitle)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if date.Valid {
			s.Date, _ = time.Parse("2006-01-02", date.String)
		}
		if instructorID.Valid {
			s.InstructorID = int(instructorID.Int64)
		}

		sessions = append(sessions, s)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sessions)
}

// CreateSession crée une nouvelle session de cours
func CreateSession(w http.ResponseWriter, r *http.Request) {
	var s models.CourseSession
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := database.DB.Exec(`
		INSERT INTO course_sessions (course_id, date, start_time, location, 
		                             instructor_id, max_participants)
		VALUES (?, ?, ?, ?, ?, ?)
	`, s.CourseID, s.Date.Format("2006-01-02"), s.StartTime, s.Location,
		s.InstructorID, s.MaxParticipants)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	s.ID = int(id)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(s)
}

// CreateParticipant inscrit un participant à une session
func CreateParticipant(w http.ResponseWriter, r *http.Request) {
	var p models.Participant
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := database.DB.Exec(`
		INSERT INTO participants (session_id, person_id, attendance_status)
		VALUES (?, ?, ?)
	`, p.SessionID, p.PersonID, p.AttendanceStatus)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	p.ID = int(id)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(p)
}

// UpdateParticipantAttendance met à jour la présence d'un participant
func UpdateParticipantAttendance(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "ID manquant", http.StatusBadRequest)
		return
	}

	var data struct {
		AttendanceStatus string `json:"attendance_status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, err := database.DB.Exec(`
		UPDATE participants
		SET attendance_status = ?
		WHERE id = ?
	`, data.AttendanceStatus, id)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Présence mise à jour"})
}
