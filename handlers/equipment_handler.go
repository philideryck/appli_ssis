package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/philideryck/appli_ssis/database"
	"github.com/philideryck/appli_ssis/models"
)

// GetEquipments retourne la liste de tous les équipements
func GetEquipments(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query(`
		SELECT id, serial_number, type, model, location, purchase_date, 
		       status, next_revision_date, revision_frequency_days, created_at
		FROM equipments
		ORDER BY id DESC
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var equipments []models.Equipment
	for rows.Next() {
		var e models.Equipment
		var purchaseDate, nextRevisionDate, createdAt sql.NullString

		err := rows.Scan(&e.ID, &e.SerialNumber, &e.Type, &e.Model, &e.Location,
			&purchaseDate, &e.Status, &nextRevisionDate, &e.RevisionFrequencyDays, &createdAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Parse dates
		if purchaseDate.Valid {
			e.PurchaseDate, _ = time.Parse("2006-01-02", purchaseDate.String)
		}
		if nextRevisionDate.Valid {
			e.NextRevisionDate, _ = time.Parse("2006-01-02", nextRevisionDate.String)
		}
		if createdAt.Valid {
			e.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt.String)
		}

		equipments = append(equipments, e)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(equipments)
}

// GetEquipment retourne un équipement spécifique
func GetEquipment(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "ID manquant", http.StatusBadRequest)
		return
	}

	var e models.Equipment
	var purchaseDate, nextRevisionDate, createdAt sql.NullString

	err := database.DB.QueryRow(`
		SELECT id, serial_number, type, model, location, purchase_date,
		       status, next_revision_date, revision_frequency_days, created_at
		FROM equipments WHERE id = ?
	`, id).Scan(&e.ID, &e.SerialNumber, &e.Type, &e.Model, &e.Location,
		&purchaseDate, &e.Status, &nextRevisionDate, &e.RevisionFrequencyDays, &createdAt)

	if err == sql.ErrNoRows {
		http.Error(w, "Équipement non trouvé", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Parse dates
	if purchaseDate.Valid {
		e.PurchaseDate, _ = time.Parse("2006-01-02", purchaseDate.String)
	}
	if nextRevisionDate.Valid {
		e.NextRevisionDate, _ = time.Parse("2006-01-02", nextRevisionDate.String)
	}
	if createdAt.Valid {
		e.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt.String)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(e)
}

// CreateEquipment crée un nouvel équipement
func CreateEquipment(w http.ResponseWriter, r *http.Request) {
	var e models.Equipment
	if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := database.DB.Exec(`
		INSERT INTO equipments (serial_number, type, model, location, purchase_date,
		                        status, next_revision_date, revision_frequency_days)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, e.SerialNumber, e.Type, e.Model, e.Location, e.PurchaseDate.Format("2006-01-02"),
		e.Status, e.NextRevisionDate.Format("2006-01-02"), e.RevisionFrequencyDays)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	e.ID = int(id)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(e)
}

// UpdateEquipment met à jour un équipement existant
func UpdateEquipment(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "ID manquant", http.StatusBadRequest)
		return
	}

	var e models.Equipment
	if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, err := database.DB.Exec(`
		UPDATE equipments
		SET serial_number = ?, type = ?, model = ?, location = ?, purchase_date = ?,
		    status = ?, next_revision_date = ?, revision_frequency_days = ?
		WHERE id = ?
	`, e.SerialNumber, e.Type, e.Model, e.Location, e.PurchaseDate.Format("2006-01-02"),
		e.Status, e.NextRevisionDate.Format("2006-01-02"), e.RevisionFrequencyDays, id)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Équipement mis à jour"})
}

// DeleteEquipment supprime un équipement
func DeleteEquipment(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "ID manquant", http.StatusBadRequest)
		return
	}

	_, err := database.DB.Exec("DELETE FROM equipments WHERE id = ?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Équipement supprimé"})
}

// GetEquipmentAlerts retourne les équipements nécessitant une révision
func GetEquipmentAlerts(w http.ResponseWriter, r *http.Request) {
	// Équipements dont la révision est dans moins de 30 jours
	rows, err := database.DB.Query(`
		SELECT id, serial_number, type, model, location, next_revision_date, status
		FROM equipments
		WHERE next_revision_date <= date('now', '+30 days')
		  AND status != 'in_maintenance'
		ORDER BY next_revision_date ASC
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var equipments []models.Equipment
	for rows.Next() {
		var e models.Equipment
		var nextRevisionDate sql.NullString

		err := rows.Scan(&e.ID, &e.SerialNumber, &e.Type, &e.Model, &e.Location,
			&nextRevisionDate, &e.Status)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if nextRevisionDate.Valid {
			e.NextRevisionDate, _ = time.Parse("2006-01-02", nextRevisionDate.String)
		}

		equipments = append(equipments, e)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(equipments)
}
