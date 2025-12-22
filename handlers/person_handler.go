package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/philideryck/appli_ssis/database"
	"github.com/philideryck/appli_ssis/models"
)

// GetPersons retourne la liste de toutes les personnes
func GetPersons(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query(`
		SELECT id, first_name, last_name, email, phone, role, active, created_at
		FROM persons
		ORDER BY last_name, first_name
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var persons []models.Person
	for rows.Next() {
		var p models.Person
		var active int
		var createdAt sql.NullString

		err := rows.Scan(&p.ID, &p.FirstName, &p.LastName, &p.Email, &p.Phone,
			&p.Role, &active, &createdAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		p.Active = active == 1
		if createdAt.Valid {
			p.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt.String)
		}

		persons = append(persons, p)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(persons)
}

// CreatePerson crée une nouvelle personne
func CreatePerson(w http.ResponseWriter, r *http.Request) {
	var p models.Person
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	active := 0
	if p.Active {
		active = 1
	}

	result, err := database.DB.Exec(`
		INSERT INTO persons (first_name, last_name, email, phone, role, active)
		VALUES (?, ?, ?, ?, ?, ?)
	`, p.FirstName, p.LastName, p.Email, p.Phone, p.Role, active)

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

// GetBuildings retourne la liste de tous les bâtiments
func GetBuildings(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query(`
		SELECT id, name, address, floors_count, capacity, plan_file_path, created_at
		FROM buildings
		ORDER BY name
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var buildings []models.Building
	for rows.Next() {
		var b models.Building
		var createdAt sql.NullString

		err := rows.Scan(&b.ID, &b.Name, &b.Address, &b.FloorsCount, &b.Capacity,
			&b.PlanFilePath, &createdAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if createdAt.Valid {
			b.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt.String)
		}

		buildings = append(buildings, b)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(buildings)
}

// CreateBuilding crée un nouveau bâtiment
func CreateBuilding(w http.ResponseWriter, r *http.Request) {
	var b models.Building
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := database.DB.Exec(`
		INSERT INTO buildings (name, address, floors_count, capacity, plan_file_path)
		VALUES (?, ?, ?, ?, ?)
	`, b.Name, b.Address, b.FloorsCount, b.Capacity, b.PlanFilePath)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	b.ID = int(id)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(b)
}

// GetBuildingOrganigramme retourne l'organigramme d'un bâtiment
func GetBuildingOrganigramme(w http.ResponseWriter, r *http.Request) {
	buildingID := r.URL.Query().Get("building_id")
	if buildingID == "" {
		http.Error(w, "building_id manquant", http.StatusBadRequest)
		return
	}

	rows, err := database.DB.Query(`
		SELECT ba.id, ba.person_id, ba.building_id, ba.role_type, ba.floor_zone,
		       ba.start_date, ba.end_date, p.first_name, p.last_name, p.email, p.phone
		FROM building_assignments ba
		JOIN persons p ON ba.person_id = p.id
		WHERE ba.building_id = ? AND (ba.end_date IS NULL OR ba.end_date >= date('now'))
		ORDER BY ba.role_type, ba.floor_zone
	`, buildingID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type AssignmentWithPerson struct {
		models.BuildingAssignment
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Email     string `json:"email"`
		Phone     string `json:"phone"`
	}

	var assignments []AssignmentWithPerson
	for rows.Next() {
		var a AssignmentWithPerson
		var startDate, endDate sql.NullString

		err := rows.Scan(&a.ID, &a.PersonID, &a.BuildingID, &a.RoleType, &a.FloorZone,
			&startDate, &endDate, &a.FirstName, &a.LastName, &a.Email, &a.Phone)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if startDate.Valid {
			a.StartDate, _ = time.Parse("2006-01-02", startDate.String)
		}
		if endDate.Valid {
			a.EndDate, _ = time.Parse("2006-01-02", endDate.String)
		}

		assignments = append(assignments, a)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(assignments)
}

// CreateAssignment crée une nouvelle affectation
func CreateAssignment(w http.ResponseWriter, r *http.Request) {
	var a models.BuildingAssignment
	if err := json.NewDecoder(r.Body).Decode(&a); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := database.DB.Exec(`
		INSERT INTO building_assignments (person_id, building_id, role_type, floor_zone, start_date)
		VALUES (?, ?, ?, ?, ?)
	`, a.PersonID, a.BuildingID, a.RoleType, a.FloorZone, a.StartDate.Format("2006-01-02"))

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	a.ID = int(id)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(a)
}
