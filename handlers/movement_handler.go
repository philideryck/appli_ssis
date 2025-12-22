package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/philideryck/appli_ssis/database"
	"github.com/philideryck/appli_ssis/models"
)

// CreateMovement enregistre un nouveau mouvement d'équipement
func CreateMovement(w http.ResponseWriter, r *http.Request) {
	var m models.EquipmentMovement
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Si le mouvement est un transfert, mettre à jour la localisation de l'équipement
	if m.MovementType == "transfer" && m.ToLocation != "" {
		_, err := database.DB.Exec("UPDATE equipments SET location = ? WHERE id = ?",
			m.ToLocation, m.EquipmentID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

	// Si le mouvement est une mise en maintenance, changer le statut
	if m.MovementType == "maintenance" {
		_, err := database.DB.Exec("UPDATE equipments SET status = 'in_maintenance' WHERE id = ?",
			m.EquipmentID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

	result, err := database.DB.Exec(`
		INSERT INTO equipment_movements (equipment_id, movement_type, from_location, 
		                                 to_location, notes, user_id)
		VALUES (?, ?, ?, ?, ?, ?)
	`, m.EquipmentID, m.MovementType, m.FromLocation, m.ToLocation, m.Notes, m.UserID)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	m.ID = int(id)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(m)
}

// GetEquipmentMovements retourne l'historique des mouvements d'un équipement
func GetEquipmentMovements(w http.ResponseWriter, r *http.Request) {
	equipmentID := r.URL.Query().Get("equipment_id")
	if equipmentID == "" {
		http.Error(w, "equipment_id manquant", http.StatusBadRequest)
		return
	}

	rows, err := database.DB.Query(`
		SELECT id, equipment_id, movement_type, from_location, to_location, 
		       date, notes, user_id
		FROM equipment_movements
		WHERE equipment_id = ?
		ORDER BY date DESC
	`, equipmentID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var movements []models.EquipmentMovement
	for rows.Next() {
		var m models.EquipmentMovement
		var date sql.NullString
		var userID sql.NullInt64

		err := rows.Scan(&m.ID, &m.EquipmentID, &m.MovementType, &m.FromLocation,
			&m.ToLocation, &date, &m.Notes, &userID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if date.Valid {
			m.Date, _ = time.Parse("2006-01-02 15:04:05", date.String)
		}
		if userID.Valid {
			m.UserID = int(userID.Int64)
		}

		movements = append(movements, m)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(movements)
}

// GetAllMovements retourne tous les mouvements avec filtres optionnels
func GetAllMovements(w http.ResponseWriter, r *http.Request) {
	query := `
		SELECT m.id, m.equipment_id, m.movement_type, m.from_location, m.to_location,
		       m.date, m.notes, m.user_id, e.serial_number, e.type
		FROM equipment_movements m
		JOIN equipments e ON m.equipment_id = e.id
		WHERE 1=1
	`

	// Filtres optionnels
	movementType := r.URL.Query().Get("type")
	if movementType != "" {
		query += " AND m.movement_type = '" + movementType + "'"
	}

	query += " ORDER BY m.date DESC LIMIT 100"

	rows, err := database.DB.Query(query)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type MovementWithEquipment struct {
		models.EquipmentMovement
		SerialNumber string `json:"serial_number"`
		EquipmentType string `json:"equipment_type"`
	}

	var movements []MovementWithEquipment
	for rows.Next() {
		var m MovementWithEquipment
		var date sql.NullString
		var userID sql.NullInt64

		err := rows.Scan(&m.ID, &m.EquipmentID, &m.MovementType, &m.FromLocation,
			&m.ToLocation, &date, &m.Notes, &userID, &m.SerialNumber, &m.EquipmentType)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if date.Valid {
			m.Date, _ = time.Parse("2006-01-02 15:04:05", date.String)
		}
		if userID.Valid {
			m.UserID = int(userID.Int64)
		}

		movements = append(movements, m)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(movements)
}
