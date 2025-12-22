package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/philideryck/appli_ssis/database"
	"github.com/philideryck/appli_ssis/models"
)

// GetStockItems retourne tous les articles de stock
func GetStockItems(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query(`
		SELECT id, name, category, quantity, unit, min_threshold, location, created_at
		FROM stock_items
		ORDER BY name
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var items []models.StockItem
	for rows.Next() {
		var item models.StockItem
		var createdAt sql.NullString

		err := rows.Scan(&item.ID, &item.Name, &item.Category, &item.Quantity,
			&item.Unit, &item.MinThreshold, &item.Location, &createdAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if createdAt.Valid {
			item.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt.String)
		}

		items = append(items, item)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}

// CreateStockItem crée un nouvel article de stock
func CreateStockItem(w http.ResponseWriter, r *http.Request) {
	var item models.StockItem
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := database.DB.Exec(`
		INSERT INTO stock_items (name, category, quantity, unit, min_threshold, location)
		VALUES (?, ?, ?, ?, ?, ?)
	`, item.Name, item.Category, item.Quantity, item.Unit, item.MinThreshold, item.Location)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	item.ID = int(id)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(item)
}

// CreateStockMovement enregistre un mouvement de stock
func CreateStockMovement(w http.ResponseWriter, r *http.Request) {
	var m models.StockMovement
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Mettre à jour la quantité en stock
	quantityChange := m.Quantity
	if m.MovementType == "out" || m.MovementType == "usage" {
		quantityChange = -m.Quantity
	}

	_, err := database.DB.Exec(`
		UPDATE stock_items
		SET quantity = quantity + ?
		WHERE id = ?
	`, quantityChange, m.ItemID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	result, err := database.DB.Exec(`
		INSERT INTO stock_movements (item_id, movement_type, quantity, notes, user_id)
		VALUES (?, ?, ?, ?, ?)
	`, m.ItemID, m.MovementType, m.Quantity, m.Notes, m.UserID)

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

// GetStockAlerts retourne les articles sous le seuil minimum
func GetStockAlerts(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query(`
		SELECT id, name, category, quantity, unit, min_threshold, location
		FROM stock_items
		WHERE quantity <= min_threshold
		ORDER BY quantity ASC
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var items []models.StockItem
	for rows.Next() {
		var item models.StockItem

		err := rows.Scan(&item.ID, &item.Name, &item.Category, &item.Quantity,
			&item.Unit, &item.MinThreshold, &item.Location)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		items = append(items, item)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}

// GetSuppliers retourne la liste des fournisseurs
func GetSuppliers(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query(`
		SELECT id, name, contact, email, phone, address, created_at
		FROM suppliers
		ORDER BY name
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var suppliers []models.Supplier
	for rows.Next() {
		var s models.Supplier
		var createdAt sql.NullString

		err := rows.Scan(&s.ID, &s.Name, &s.Contact, &s.Email, &s.Phone,
			&s.Address, &createdAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if createdAt.Valid {
			s.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt.String)
		}

		suppliers = append(suppliers, s)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(suppliers)
}

// CreateSupplier crée un nouveau fournisseur
func CreateSupplier(w http.ResponseWriter, r *http.Request) {
	var s models.Supplier
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := database.DB.Exec(`
		INSERT INTO suppliers (name, contact, email, phone, address)
		VALUES (?, ?, ?, ?, ?)
	`, s.Name, s.Contact, s.Email, s.Phone, s.Address)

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
