package database

import (
	"fmt"
	"log"
)

// tableMigration représente une définition de table pour la migration
type tableMigration struct {
	name   string
	schema string
}

// getTableMigrations retourne toutes les définitions de tables à créer
func getTableMigrations() []tableMigration {
	return []tableMigration{
		{
			name: "users",
			schema: `CREATE TABLE IF NOT EXISTS users (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				username TEXT UNIQUE NOT NULL,
				password_hash TEXT NOT NULL,
				role TEXT NOT NULL,
				active INTEGER DEFAULT 1,
				created_at DATETIME DEFAULT CURRENT_TIMESTAMP
			)`,
		},
		{
			name: "equipments",
			schema: `CREATE TABLE IF NOT EXISTS equipments (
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
			)`,
		},
		{
			name: "equipment_movements",
			schema: `CREATE TABLE IF NOT EXISTS equipment_movements (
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
			)`,
		},
		{
			name: "equipment_maintenance",
			schema: `CREATE TABLE IF NOT EXISTS equipment_maintenance (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				equipment_id INTEGER NOT NULL,
				maintenance_date DATE NOT NULL,
				maintenance_type TEXT,
				technician TEXT,
				notes TEXT,
				next_date DATE,
				FOREIGN KEY (equipment_id) REFERENCES equipments(id)
			)`,
		},
		{
			name: "courses",
			schema: `CREATE TABLE IF NOT EXISTS courses (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				title TEXT NOT NULL,
				description TEXT,
				duration_hours REAL,
				type TEXT,
				prerequisites TEXT,
				created_at DATETIME DEFAULT CURRENT_TIMESTAMP
			)`,
		},
		{
			name: "course_sessions",
			schema: `CREATE TABLE IF NOT EXISTS course_sessions (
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
			)`,
		},
		{
			name: "participants",
			schema: `CREATE TABLE IF NOT EXISTS participants (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				session_id INTEGER NOT NULL,
				person_id INTEGER NOT NULL,
				attendance_status TEXT DEFAULT 'registered',
				certification_date DATE,
				expiry_date DATE,
				FOREIGN KEY (session_id) REFERENCES course_sessions(id),
				FOREIGN KEY (person_id) REFERENCES persons(id)
			)`,
		},
		{
			name: "exercises",
			schema: `CREATE TABLE IF NOT EXISTS exercises (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				type TEXT NOT NULL,
				date DATE NOT NULL,
				building_id INTEGER,
				participants_count INTEGER,
				duration_minutes INTEGER,
				notes TEXT,
				success_rating INTEGER,
				FOREIGN KEY (building_id) REFERENCES buildings(id)
			)`,
		},
		{
			name: "persons",
			schema: `CREATE TABLE IF NOT EXISTS persons (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				first_name TEXT NOT NULL,
				last_name TEXT NOT NULL,
				email TEXT,
				phone TEXT,
				role TEXT,
				active INTEGER DEFAULT 1,
				created_at DATETIME DEFAULT CURRENT_TIMESTAMP
			)`,
		},
		{
			name: "buildings",
			schema: `CREATE TABLE IF NOT EXISTS buildings (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				name TEXT NOT NULL,
				address TEXT,
				floors_count INTEGER,
				capacity INTEGER,
				plan_file_path TEXT,
				created_at DATETIME DEFAULT CURRENT_TIMESTAMP
			)`,
		},
		{
			name: "building_assignments",
			schema: `CREATE TABLE IF NOT EXISTS building_assignments (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				person_id INTEGER NOT NULL,
				building_id INTEGER NOT NULL,
				role_type TEXT,
				floor_zone TEXT,
				start_date DATE,
				end_date DATE,
				FOREIGN KEY (person_id) REFERENCES persons(id),
				FOREIGN KEY (building_id) REFERENCES buildings(id)
			)`,
		},
		{
			name: "stock_items",
			schema: `CREATE TABLE IF NOT EXISTS stock_items (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				name TEXT NOT NULL,
				category TEXT,
				quantity INTEGER DEFAULT 0,
				unit TEXT,
				min_threshold INTEGER,
				location TEXT,
				created_at DATETIME DEFAULT CURRENT_TIMESTAMP
			)`,
		},
		{
			name: "stock_movements",
			schema: `CREATE TABLE IF NOT EXISTS stock_movements (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				item_id INTEGER NOT NULL,
				movement_type TEXT NOT NULL,
				quantity INTEGER NOT NULL,
				date DATETIME DEFAULT CURRENT_TIMESTAMP,
				notes TEXT,
				user_id INTEGER,
				FOREIGN KEY (item_id) REFERENCES stock_items(id),
				FOREIGN KEY (user_id) REFERENCES users(id)
			)`,
		},
		{
			name: "suppliers",
			schema: `CREATE TABLE IF NOT EXISTS suppliers (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				name TEXT NOT NULL,
				contact TEXT,
				email TEXT,
				phone TEXT,
				address TEXT,
				created_at DATETIME DEFAULT CURRENT_TIMESTAMP
			)`,
		},
		{
			name: "orders",
			schema: `CREATE TABLE IF NOT EXISTS orders (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				supplier_id INTEGER NOT NULL,
				order_date DATE NOT NULL,
				delivery_date DATE,
				status TEXT DEFAULT 'pending',
				total_amount REAL,
				FOREIGN KEY (supplier_id) REFERENCES suppliers(id)
			)`,
		},
		{
			name: "alerts",
			schema: `CREATE TABLE IF NOT EXISTS alerts (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				type TEXT NOT NULL,
				message TEXT NOT NULL,
				severity TEXT DEFAULT 'info',
				related_id INTEGER,
				created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
				resolved INTEGER DEFAULT 0,
				resolved_at DATETIME
			)`,
		},
	}
}

// RunMigrations crée toutes les tables nécessaires dans la base de données
func RunMigrations() error {
	migrations := getTableMigrations()

	for _, migration := range migrations {
		if _, err := DB.Exec(migration.schema); err != nil {
			return fmt.Errorf("failed to create table %s: %w", migration.name, err)
		}
	}

	log.Println("Migrations exécutées avec succès")
	return nil
}
