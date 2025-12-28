package services

import (
	"database/sql"
	"log"
	"time"

	"github.com/philideryck/appli_ssis/database"
)

// alertCheckConfig defines the configuration for an alert check
type alertCheckConfig struct {
	query     string
	alertType string
	scanFunc  func(*sql.Rows) (id int, message string, severity string, err error)
}

// checkAndCreateAlerts is a generic function to check conditions and create alerts
func checkAndCreateAlerts(config alertCheckConfig) error {
	rows, err := database.DB.Query(config.query)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		id, message, severity, err := config.scanFunc(rows)
		if err != nil {
			log.Printf("Erreur lors de la lecture d'une ligne: %v", err)
			continue
		}

		// Vérifier si une alerte existe déjà pour cet élément
		var existingAlert int
		err = database.DB.QueryRow(`
			SELECT COUNT(*) FROM alerts
			WHERE type = ? AND related_id = ? AND resolved = 0
		`, config.alertType, id).Scan(&existingAlert)

		if err == nil && existingAlert == 0 {
			// Créer une nouvelle alerte
			_, err = database.DB.Exec(`
				INSERT INTO alerts (type, message, severity, related_id)
				VALUES (?, ?, ?, ?)
			`, config.alertType, message, severity, id)

			if err != nil {
				log.Printf("Erreur lors de la création d'une alerte: %v", err)
			} else {
				log.Printf("Alerte créée pour %s (ID: %d)", config.alertType, id)
			}
		}
	}

	return nil
}

// CheckEquipmentRevisions vérifie les équipements nécessitant une révision et crée des alertes
func CheckEquipmentRevisions() error {
	config := alertCheckConfig{
		query: `
			SELECT id, serial_number, type, next_revision_date
			FROM equipments
			WHERE next_revision_date <= date('now', '+30 days')
			  AND next_revision_date >= date('now')
			  AND status != 'in_maintenance'
		`,
		alertType: "equipment_revision",
		scanFunc: func(rows *sql.Rows) (int, string, string, error) {
			var id int
			var serialNumber, equipType, nextRevisionDate string
			err := rows.Scan(&id, &serialNumber, &equipType, &nextRevisionDate)
			if err != nil {
				return 0, "", "", err
			}

			// Calculer le nombre de jours avant la révision
			revDate, _ := time.Parse("2006-01-02", nextRevisionDate)
			daysUntil := int(time.Until(revDate).Hours() / 24)

			// Déterminer la sévérité en fonction du délai
			var severity string
			if daysUntil <= 7 {
				severity = "high"
			} else if daysUntil <= 15 {
				severity = "medium"
			} else {
				severity = "low"
			}

			message := "L'équipement " + serialNumber + " (" + equipType + ") nécessite une révision"
			return id, message, severity, nil
		},
	}

	return checkAndCreateAlerts(config)
}

// CheckCertificationExpiry vérifie les certifications expirant bientôt
func CheckCertificationExpiry() error {
	config := alertCheckConfig{
		query: `
			SELECT p.id, p.person_id, p.expiry_date, per.first_name, per.last_name
			FROM participants p
			JOIN persons per ON p.person_id = per.id
			WHERE p.expiry_date <= date('now', '+30 days')
			  AND p.expiry_date >= date('now')
		`,
		alertType: "certification_expiry",
		scanFunc: func(rows *sql.Rows) (int, string, string, error) {
			var id, personID int
			var expiryDate, firstName, lastName string
			err := rows.Scan(&id, &personID, &expiryDate, &firstName, &lastName)
			if err != nil {
				return 0, "", "", err
			}

			message := "La certification de " + firstName + " " + lastName + " expire le " + expiryDate
			return id, message, "medium", nil
		},
	}

	return checkAndCreateAlerts(config)
}

// CheckLowStock vérifie les articles de stock en dessous du seuil minimum
func CheckLowStock() error {
	config := alertCheckConfig{
		query: `
			SELECT id, name, quantity, min_threshold
			FROM stock_items
			WHERE quantity <= min_threshold
		`,
		alertType: "low_stock",
		scanFunc: func(rows *sql.Rows) (int, string, string, error) {
			var id, quantity, minThreshold int
			var name string
			err := rows.Scan(&id, &name, &quantity, &minThreshold)
			if err != nil {
				return 0, "", "", err
			}

			// Déterminer la sévérité en fonction de la quantité
			var severity string
			if quantity == 0 {
				severity = "high"
			} else if quantity <= minThreshold/2 {
				severity = "medium"
			} else {
				severity = "low"
			}

			message := "Stock faible pour " + name
			return id, message, severity, nil
		},
	}

	return checkAndCreateAlerts(config)
}

// RunAllAlertChecks exécute toutes les vérifications d'alertes
func RunAllAlertChecks() {
	log.Println("Exécution des vérifications d'alertes...")

	// Ajouter un petit délai pour éviter les conflits de base de données
	time.Sleep(2 * time.Second)

	if err := CheckEquipmentRevisions(); err != nil {
		log.Printf("Erreur lors de la vérification des révisions: %v", err)
	}

	if err := CheckCertificationExpiry(); err != nil {
		log.Printf("Erreur lors de la vérification des certifications: %v", err)
	}

	if err := CheckLowStock(); err != nil {
		log.Printf("Erreur lors de la vérification du stock: %v", err)
	}

	log.Println("Vérifications d'alertes terminées")
}
