package services

import (
	"log"
	"time"

	"github.com/philideryck/appli_ssis/database"
)

// CheckEquipmentRevisions vérifie les équipements nécessitant une révision et crée des alertes
func CheckEquipmentRevisions() error {
	// Rechercher les équipements dont la révision est proche (30, 15, 7 jours)
	rows, err := database.DB.Query(`
		SELECT id, serial_number, type, next_revision_date
		FROM equipments
		WHERE next_revision_date <= date('now', '+30 days')
		  AND next_revision_date >= date('now')
		  AND status != 'in_maintenance'
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		var serialNumber, equipType, nextRevisionDate string
		rows.Scan(&id, &serialNumber, &equipType, &nextRevisionDate)

		// Calculer le nombre de jours avant la révision
		revDate, _ := time.Parse("2006-01-02", nextRevisionDate)
		daysUntil := int(time.Until(revDate).Hours() / 24)

		var severity string
		if daysUntil <= 7 {
			severity = "high"
		} else if daysUntil <= 15 {
			severity = "medium"
		} else {
			severity = "low"
		}

		// Vérifier si une alerte existe déjà pour cet équipement
		var existingAlert int
		err := database.DB.QueryRow(`
			SELECT COUNT(*) FROM alerts
			WHERE type = 'equipment_revision' AND related_id = ? AND resolved = 0
		`, id).Scan(&existingAlert)

		if err == nil && existingAlert == 0 {
			// Créer une nouvelle alerte
			message := "L'équipement " + serialNumber + " (" + equipType + ") nécessite une révision"

			_, err = database.DB.Exec(`
				INSERT INTO alerts (type, message, severity, related_id)
				VALUES (?, ?, ?, ?)
			`, "equipment_revision", message, severity, id)

			if err != nil {
				log.Printf("Erreur lors de la création d'une alerte: %v", err)
			} else {
				log.Printf("Alerte créée pour l'équipement %s", serialNumber)
			}
		}
	}

	return nil
}

// CheckCertificationExpiry vérifie les certifications expirant bientôt
func CheckCertificationExpiry() error {
	rows, err := database.DB.Query(`
		SELECT p.id, p.person_id, p.expiry_date, per.first_name, per.last_name
		FROM participants p
		JOIN persons per ON p.person_id = per.id
		WHERE p.expiry_date <= date('now', '+30 days')
		  AND p.expiry_date >= date('now')
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var id, personID int
		var expiryDate, firstName, lastName string
		rows.Scan(&id, &personID, &expiryDate, &firstName, &lastName)

		// Vérifier si une alerte existe déjà
		var existingAlert int
		err := database.DB.QueryRow(`
			SELECT COUNT(*) FROM alerts
			WHERE type = 'certification_expiry' AND related_id = ? AND resolved = 0
		`, id).Scan(&existingAlert)

		if err == nil && existingAlert == 0 {
			message := "La certification de " + firstName + " " + lastName + " expire le " + expiryDate

			_, err = database.DB.Exec(`
				INSERT INTO alerts (type, message, severity, related_id)
				VALUES (?, ?, ?, ?)
			`, "certification_expiry", message, "medium", id)

			if err != nil {
				log.Printf("Erreur lors de la création d'une alerte: %v", err)
			}
		}
	}

	return nil
}

// CheckLowStock vérifie les articles de stock en dessous du seuil minimum
func CheckLowStock() error {
	rows, err := database.DB.Query(`
		SELECT id, name, quantity, min_threshold
		FROM stock_items
		WHERE quantity <= min_threshold
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var id, quantity, minThreshold int
		var name string
		rows.Scan(&id, &name, &quantity, &minThreshold)

		// Vérifier si une alerte existe déjà
		var existingAlert int
		err := database.DB.QueryRow(`
			SELECT COUNT(*) FROM alerts
			WHERE type = 'low_stock' AND related_id = ? AND resolved = 0
		`, id).Scan(&existingAlert)

		if err == nil && existingAlert == 0 {
			var severity string
			if quantity == 0 {
				severity = "high"
			} else if quantity <= minThreshold/2 {
				severity = "medium"
			} else {
				severity = "low"
			}

			message := "Stock faible pour " + name

			_, err = database.DB.Exec(`
				INSERT INTO alerts (type, message, severity, related_id)
				VALUES (?, ?, ?, ?)
			`, "low_stock", message, severity, id)

			if err != nil {
				log.Printf("Erreur lors de la création d'une alerte: %v", err)
			}
		}
	}

	return nil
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
