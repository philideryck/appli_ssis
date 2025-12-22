package main

import (
	"html/template"
	"log"
	"net/http"
	"time"

	"github.com/philideryck/appli_ssis/database"
	"github.com/philideryck/appli_ssis/handlers"
	"github.com/philideryck/appli_ssis/services"
)

func main() {
	// Initialiser la base de données
	err := database.InitDB("./database/appli_ssis.db")
	if err != nil {
		log.Fatal("Erreur d'initialisation de la base de données:", err)
	}
	defer database.CloseDB()

	// Exécuter les migrations
	err = database.RunMigrations()
	if err != nil {
		log.Fatal("Erreur lors de l'exécution des migrations:", err)
	}

	// Insérer des données de démonstration
	seedDatabase()

	// Planifier les vérifications d'alertes toutes les 24 heures
	go func() {
		// Attendre 10 secondes avant la première vérification
		time.Sleep(10 * time.Second)
		services.RunAllAlertChecks()

		// Puis toutes les 24 heures
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			services.RunAllAlertChecks()
		}
	}()

	// Configuration du routeur
	mux := http.NewServeMux()

	// Routes pour les pages web
	mux.HandleFunc("/", serveDashboard)
	mux.HandleFunc("/equipment", serveEquipmentList)
	mux.HandleFunc("/equipment/movements", serveMovementsList)
	mux.HandleFunc("/courses", serveCoursesList)
	mux.HandleFunc("/courses/planning", servePlanning)
	mux.HandleFunc("/persons", servePersonsList)
	mux.HandleFunc("/stock", serveStockList)

	// Routes API - Équipements
	mux.HandleFunc("/api/equipments", handleEquipments)
	mux.HandleFunc("/api/equipments/alerts", handlers.GetEquipmentAlerts)

	// Routes API - Mouvements
	mux.HandleFunc("/api/movements", handleMovements)

	// Routes API - Cours et Sessions
	mux.HandleFunc("/api/courses", handleCourses)
	mux.HandleFunc("/api/sessions", handleSessions)
	mux.HandleFunc("/api/participants", handlers.CreateParticipant)
	mux.HandleFunc("/api/participants/attendance", handlers.UpdateParticipantAttendance)

	// Routes API - Personnes et Bâtiments
	mux.HandleFunc("/api/persons", handlePersons)
	mux.HandleFunc("/api/buildings", handleBuildings)
	mux.HandleFunc("/api/buildings/organigramme", handlers.GetBuildingOrganigramme)
	mux.HandleFunc("/api/assignments", handlers.CreateAssignment)

	// Routes API - Stock
	mux.HandleFunc("/api/stock", handleStock)
	mux.HandleFunc("/api/stock/movements", handlers.CreateStockMovement)
	mux.HandleFunc("/api/stock/alerts", handlers.GetStockAlerts)
	mux.HandleFunc("/api/suppliers", handleSuppliers)

	// Routes API - Dashboard et Alertes
	mux.HandleFunc("/api/dashboard/stats", handlers.GetDashboardStats)
	mux.HandleFunc("/api/alerts", handlers.GetAlerts)

	// Fichiers statiques
	fs := http.FileServer(http.Dir("./static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// Démarrer le serveur
	log.Println("Serveur démarré sur http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

// Handlers pour les routes des équipements
func handleEquipments(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if r.URL.Query().Get("id") != "" {
			handlers.GetEquipment(w, r)
		} else {
			handlers.GetEquipments(w, r)
		}
	case http.MethodPost:
		handlers.CreateEquipment(w, r)
	case http.MethodPut:
		handlers.UpdateEquipment(w, r)
	case http.MethodDelete:
		handlers.DeleteEquipment(w, r)
	default:
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
	}
}

// Handlers pour les mouvements
func handleMovements(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if r.URL.Query().Get("equipment_id") != "" {
			handlers.GetEquipmentMovements(w, r)
		} else {
			handlers.GetAllMovements(w, r)
		}
	case http.MethodPost:
		handlers.CreateMovement(w, r)
	default:
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
	}
}

// Handlers pour les cours
func handleCourses(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		handlers.GetCourses(w, r)
	case http.MethodPost:
		handlers.CreateCourse(w, r)
	default:
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
	}
}

// Handlers pour les sessions
func handleSessions(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		handlers.GetSessions(w, r)
	case http.MethodPost:
		handlers.CreateSession(w, r)
	default:
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
	}
}

// Handlers pour les personnes
func handlePersons(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		handlers.GetPersons(w, r)
	case http.MethodPost:
		handlers.CreatePerson(w, r)
	default:
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
	}
}

// Handlers pour les bâtiments
func handleBuildings(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		handlers.GetBuildings(w, r)
	case http.MethodPost:
		handlers.CreateBuilding(w, r)
	default:
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
	}
}

// Handlers pour le stock
func handleStock(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		handlers.GetStockItems(w, r)
	case http.MethodPost:
		handlers.CreateStockItem(w, r)
	default:
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
	}
}

// Handlers pour les fournisseurs
func handleSuppliers(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		handlers.GetSuppliers(w, r)
	case http.MethodPost:
		handlers.CreateSupplier(w, r)
	default:
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
	}
}

// Fonctions pour servir les pages HTML
func serveDashboard(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "dashboard.html", map[string]string{"Title": "Tableau de Bord"})
}

func serveEquipmentList(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "equipment/list.html", map[string]string{"Title": "Équipements"})
}

func serveMovementsList(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "equipment/movements.html", map[string]string{"Title": "Mouvements"})
}

func serveCoursesList(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "courses/list.html", map[string]string{"Title": "Cours"})
}

func servePlanning(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "courses/planning.html", map[string]string{"Title": "Planning"})
}

func servePersonsList(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "persons/list.html", map[string]string{"Title": "Personnel"})
}

func serveStockList(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "stock/list.html", map[string]string{"Title": "Stock"})
}

// Fonction utilitaire pour rendre les templates
func renderTemplate(w http.ResponseWriter, page string, data interface{}) {
	tmpl, err := template.ParseFiles("templates/layout.html", "templates/"+page)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	err = tmpl.ExecuteTemplate(w, "layout.html", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// Fonction pour insérer des données de démonstration
func seedDatabase() {
	// Vérifier si des données existent déjà
	var count int
	database.DB.QueryRow("SELECT COUNT(*) FROM equipments").Scan(&count)
	if count > 0 {
		log.Println("Données de démonstration déjà présentes")
		return
	}

	log.Println("Insertion des données de démonstration...")

	// Insérer des équipements
	equipments := []struct {
		serial, equipType, model, location, status string
		revisionDays                               int
	}{
		{"EXT-001", "extincteur", "CO2 5kg", "Bâtiment A - RDC", "operational", 365},
		{"EXT-002", "extincteur", "Poudre ABC 6kg", "Bâtiment A - 1er étage", "operational", 365},
		{"RIA-001", "ria", "DN25-30m", "Bâtiment A - RDC", "operational", 365},
		{"DET-001", "detecteur", "Fumée optique", "Bâtiment A - Bureau 101", "operational", 180},
		{"DET-002", "detecteur", "Fumée optique", "Bâtiment A - Bureau 102", "in_maintenance", 180},
	}

	for _, e := range equipments {
		database.DB.Exec(`
			INSERT INTO equipments (serial_number, type, model, location, status, 
			                        next_revision_date, revision_frequency_days)
			VALUES (?, ?, ?, ?, ?, date('now', '+30 days'), ?)
		`, e.serial, e.equipType, e.model, e.location, e.status, e.revisionDays)
	}

	// Insérer des personnes
	persons := []struct {
		firstName, lastName, email, phone, role string
	}{
		{"Jean", "Dupont", "jean.dupont@example.com", "0601020304", "responsable"},
		{"Marie", "Martin", "marie.martin@example.com", "0602030405", "serre-file"},
		{"Pierre", "Durand", "pierre.durand@example.com", "0603040506", "équipier"},
		{"Sophie", "Bernard", "sophie.bernard@example.com", "0604050607", "instructeur"},
	}

	for _, p := range persons {
		database.DB.Exec(`
			INSERT INTO persons (first_name, last_name, email, phone, role, active)
			VALUES (?, ?, ?, ?, ?, 1)
		`, p.firstName, p.lastName, p.email, p.phone, p.role)
	}

	// Insérer des cours
	courses := []struct {
		title, description, courseType string
		duration                       float64
	}{
		{"Formation Équipier de Première Intervention", "Formation de base pour les EPI", "mixte", 3.5},
		{"Manipulation des Extincteurs", "Apprentissage pratique de l'utilisation des extincteurs", "pratique", 2.0},
		{"Évacuation Incendie", "Procédures d'évacuation en cas d'incendie", "théorique", 1.5},
	}

	for _, c := range courses {
		database.DB.Exec(`
			INSERT INTO courses (title, description, type, duration_hours)
			VALUES (?, ?, ?, ?)
		`, c.title, c.description, c.courseType, c.duration)
	}

	// Insérer des bâtiments
	database.DB.Exec(`
		INSERT INTO buildings (name, address, floors_count, capacity)
		VALUES ('Bâtiment A', '123 Rue de la Sécurité', 3, 150)
	`)

	// Insérer des articles de stock
	stockItems := []struct {
		name, category, unit, location string
		quantity, threshold            int
	}{
		{"Gants anti-chaleur", "EPI", "paires", "Magasin A", 45, 20},
		{"Casques F2", "EPI", "unités", "Magasin A", 8, 15},
		{"Piles 9V", "consommable", "unités", "Magasin B", 35, 30},
		{"Extincteurs poudre - recharge", "pièce", "kg", "Atelier", 12, 10},
	}

	for _, s := range stockItems {
		database.DB.Exec(`
			INSERT INTO stock_items (name, category, quantity, unit, min_threshold, location)
			VALUES (?, ?, ?, ?, ?, ?)
		`, s.name, s.category, s.quantity, s.unit, s.threshold, s.location)
	}

	log.Println("Données de démonstration insérées avec succès")
}
