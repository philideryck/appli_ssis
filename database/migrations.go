package database

import (
	"log"
)

// RunMigrations crée toutes les tables nécessaires dans la base de données
func RunMigrations() error {
	// Table des utilisateurs
	_, err := DB.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT UNIQUE NOT NULL,
			password_hash TEXT NOT NULL,
			role TEXT NOT NULL,
			active INTEGER DEFAULT 1,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return err
	}

	// Table des équipements
	_, err = DB.Exec(`
		CREATE TABLE IF NOT EXISTS equipments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			serial_number TEXT UNIQUE NOT NULL,
			type TEXT NOT NULL,
			model TEXT,
			location TEXT,
			purchase_date DATE,
			status TEXT DEFAULT 'operational',
			next_revision_date DATE,
			revision_frequency_days INTEGER DEFAULT 365,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return err
	}

	// Table des mouvements d'équipements
	_, err = DB.Exec(`
		CREATE TABLE IF NOT EXISTS equipment_movements (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			equipment_id INTEGER NOT NULL,
			movement_type TEXT NOT NULL,
			from_location TEXT,
			to_location TEXT,
			date DATETIME DEFAULT CURRENT_TIMESTAMP,
			notes TEXT,
			user_id INTEGER,
			FOREIGN KEY (equipment_id) REFERENCES equipments(id),
			FOREIGN KEY (user_id) REFERENCES users(id)
		)
	`)
	if err != nil {
		return err
	}

	// Table de maintenance des équipements
	_, err = DB.Exec(`
		CREATE TABLE IF NOT EXISTS equipment_maintenance (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			equipment_id INTEGER NOT NULL,
			maintenance_date DATE NOT NULL,
			maintenance_type TEXT,
			technician TEXT,
			notes TEXT,
			next_date DATE,
			FOREIGN KEY (equipment_id) REFERENCES equipments(id)
		)
	`)
	if err != nil {
		return err
	}

	// Table des cours
	_, err = DB.Exec(`
		CREATE TABLE IF NOT EXISTS courses (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			description TEXT,
			duration_hours REAL,
			type TEXT,
			prerequisites TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return err
	}

	// Table des sessions de cours
	_, err = DB.Exec(`
		CREATE TABLE IF NOT EXISTS course_sessions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			course_id INTEGER NOT NULL,
			date DATE NOT NULL,
			start_time TIME,
			location TEXT,
			instructor_id INTEGER,
			max_participants INTEGER,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (course_id) REFERENCES courses(id),
			FOREIGN KEY (instructor_id) REFERENCES persons(id)
		)
	`)
	if err != nil {
		return err
	}

	// Table des participants
	_, err = DB.Exec(`
		CREATE TABLE IF NOT EXISTS participants (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			session_id INTEGER NOT NULL,
			person_id INTEGER NOT NULL,
			attendance_status TEXT DEFAULT 'registered',
			certification_date DATE,
			expiry_date DATE,
			FOREIGN KEY (session_id) REFERENCES course_sessions(id),
			FOREIGN KEY (person_id) REFERENCES persons(id)
		)
	`)
	if err != nil {
		return err
	}

	// Table des exercices
	_, err = DB.Exec(`
		CREATE TABLE IF NOT EXISTS exercises (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			type TEXT NOT NULL,
			date DATE NOT NULL,
			building_id INTEGER,
			participants_count INTEGER,
			duration_minutes INTEGER,
			notes TEXT,
			success_rating INTEGER,
			FOREIGN KEY (building_id) REFERENCES buildings(id)
		)
	`)
	if err != nil {
		return err
	}

	// Table des personnes
	_, err = DB.Exec(`
		CREATE TABLE IF NOT EXISTS persons (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			first_name TEXT NOT NULL,
			last_name TEXT NOT NULL,
			email TEXT,
			phone TEXT,
			role TEXT,
			active INTEGER DEFAULT 1,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return err
	}

	// Table des bâtiments
	_, err = DB.Exec(`
		CREATE TABLE IF NOT EXISTS buildings (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			address TEXT,
			floors_count INTEGER,
			capacity INTEGER,
			plan_file_path TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return err
	}

	// Table des affectations de bâtiments
	_, err = DB.Exec(`
		CREATE TABLE IF NOT EXISTS building_assignments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			person_id INTEGER NOT NULL,
			building_id INTEGER NOT NULL,
			role_type TEXT,
			floor_zone TEXT,
			start_date DATE,
			end_date DATE,
			FOREIGN KEY (person_id) REFERENCES persons(id),
			FOREIGN KEY (building_id) REFERENCES buildings(id)
		)
	`)
	if err != nil {
		return err
	}

	// Table des articles de stock
	_, err = DB.Exec(`
		CREATE TABLE IF NOT EXISTS stock_items (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			category TEXT,
			quantity INTEGER DEFAULT 0,
			unit TEXT,
			min_threshold INTEGER,
			location TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return err
	}

	// Table des mouvements de stock
	_, err = DB.Exec(`
		CREATE TABLE IF NOT EXISTS stock_movements (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			item_id INTEGER NOT NULL,
			movement_type TEXT NOT NULL,
			quantity INTEGER NOT NULL,
			date DATETIME DEFAULT CURRENT_TIMESTAMP,
			notes TEXT,
			user_id INTEGER,
			FOREIGN KEY (item_id) REFERENCES stock_items(id),
			FOREIGN KEY (user_id) REFERENCES users(id)
		)
	`)
	if err != nil {
		return err
	}

	// Table des fournisseurs
	_, err = DB.Exec(`
		CREATE TABLE IF NOT EXISTS suppliers (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			contact TEXT,
			email TEXT,
			phone TEXT,
			address TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return err
	}

	// Table des commandes
	_, err = DB.Exec(`
		CREATE TABLE IF NOT EXISTS orders (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			supplier_id INTEGER NOT NULL,
			order_date DATE NOT NULL,
			delivery_date DATE,
			status TEXT DEFAULT 'pending',
			total_amount REAL,
			FOREIGN KEY (supplier_id) REFERENCES suppliers(id)
		)
	`)
	if err != nil {
		return err
	}

	// Table des alertes
	_, err = DB.Exec(`
		CREATE TABLE IF NOT EXISTS alerts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			type TEXT NOT NULL,
			message TEXT NOT NULL,
			severity TEXT DEFAULT 'info',
			related_id INTEGER,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			resolved INTEGER DEFAULT 0,
			resolved_at DATETIME
		)
	`)
	if err != nil {
		return err
	}

	log.Println("Migrations exécutées avec succès")
	return nil
}
