package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/philideryck/appli_ssis/database"
)

// DashboardStats représente les statistiques du tableau de bord
type DashboardStats struct {
	TotalEquipments       int                    `json:"total_equipments"`
	EquipmentsByType      map[string]int         `json:"equipments_by_type"`
	EquipmentsByStatus    map[string]int         `json:"equipments_by_status"`
	UpcomingRevisions     int                    `json:"upcoming_revisions"`
	UpcomingSessions      int                    `json:"upcoming_sessions"`
	ActiveAlerts          int                    `json:"active_alerts"`
	LowStockItems         int                    `json:"low_stock_items"`
	ActivePersons         int                    `json:"active_persons"`
}

// GetDashboardStats retourne les statistiques pour le tableau de bord
func GetDashboardStats(w http.ResponseWriter, r *http.Request) {
	stats := DashboardStats{
		EquipmentsByType:   make(map[string]int),
		EquipmentsByStatus: make(map[string]int),
	}

	// Total d'équipements
	err := database.DB.QueryRow("SELECT COUNT(*) FROM equipments").Scan(&stats.TotalEquipments)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Équipements par type
	rows, err := database.DB.Query("SELECT type, COUNT(*) FROM equipments GROUP BY type")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	for rows.Next() {
		var equipType string
		var count int
		rows.Scan(&equipType, &count)
		stats.EquipmentsByType[equipType] = count
	}
	rows.Close()

	// Équipements par statut
	rows, err = database.DB.Query("SELECT status, COUNT(*) FROM equipments GROUP BY status")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	for rows.Next() {
		var status string
		var count int
		rows.Scan(&status, &count)
		stats.EquipmentsByStatus[status] = count
	}
	rows.Close()

	// Révisions à venir (dans les 30 prochains jours)
	err = database.DB.QueryRow(`
		SELECT COUNT(*) FROM equipments
		WHERE next_revision_date <= date('now', '+30 days')
		  AND status != 'in_maintenance'
	`).Scan(&stats.UpcomingRevisions)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Sessions de cours à venir
	err = database.DB.QueryRow(`
		SELECT COUNT(*) FROM course_sessions
		WHERE date >= date('now')
	`).Scan(&stats.UpcomingSessions)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Alertes actives
	err = database.DB.QueryRow(`
		SELECT COUNT(*) FROM alerts
		WHERE resolved = 0
	`).Scan(&stats.ActiveAlerts)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Articles de stock faibles
	err = database.DB.QueryRow(`
		SELECT COUNT(*) FROM stock_items
		WHERE quantity <= min_threshold
	`).Scan(&stats.LowStockItems)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Personnes actives
	err = database.DB.QueryRow(`
		SELECT COUNT(*) FROM persons
		WHERE active = 1
	`).Scan(&stats.ActivePersons)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

// GetAlerts retourne toutes les alertes actives
func GetAlerts(w http.ResponseWriter, r *http.Request) {
	type Alert struct {
		ID         int       `json:"id"`
		Type       string    `json:"type"`
		Message    string    `json:"message"`
		Severity   string    `json:"severity"`
		RelatedID  int       `json:"related_id"`
		CreatedAt  time.Time `json:"created_at"`
		Resolved   bool      `json:"resolved"`
		ResolvedAt time.Time `json:"resolved_at,omitempty"`
	}

	rows, err := database.DB.Query(`
		SELECT id, type, message, severity, related_id, created_at, resolved, resolved_at
		FROM alerts
		WHERE resolved = 0
		ORDER BY severity DESC, created_at DESC
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var alerts []Alert
	for rows.Next() {
		var a Alert
		var createdAt, resolvedAt sql.NullString
		var resolved int

		err := rows.Scan(&a.ID, &a.Type, &a.Message, &a.Severity, &a.RelatedID,
			&createdAt, &resolved, &resolvedAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		a.Resolved = resolved == 1
		if createdAt.Valid {
			a.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt.String)
		}
		if resolvedAt.Valid {
			a.ResolvedAt, _ = time.Parse("2006-01-02 15:04:05", resolvedAt.String)
		}

		alerts = append(alerts, a)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(alerts)
}
