# Application de Gestion de Sécurité Incendie (SSIS)

## 🚒 Description

Application web complète de gestion pour un service de sécurité incendie, développée en Go (Golang) avec SQLite3. Cette application permet de gérer les équipements de sécurité incendie, les formations, le personnel, et la logistique de manière efficace et organisée.

## 🎯 Fonctionnalités Principales

### 1. Gestion du Matériel Incendie
- ✅ CRUD complet pour tous les équipements (extincteurs, RIA, détecteurs, etc.)
- ✅ Suivi des mouvements d'équipements
- ✅ Historique complet des déplacements
- ✅ Suivi des visites périodiques et révisions
- ✅ Alertes automatiques 30 jours avant échéance

### 2. Gestion des Formations
- ✅ Catalogue de cours
- ✅ Planning des sessions de formation
- ✅ Gestion des inscriptions et participants
- ✅ Suivi des présences
- ✅ Alertes pour les recyclages

### 3. Gestion du Personnel
- ✅ Base de données des personnes (volontaires, responsables, instructeurs)
- ✅ Gestion des rôles (serre-file, responsable incendie, équipier)
- ✅ Affectation par bâtiment/zone
- ✅ Organigrammes par bâtiment

### 4. Logistique
- ✅ Inventaire des stocks (EPI, consommables, pièces)
- ✅ Seuils d'alerte automatiques
- ✅ Suivi des mouvements de stock
- ✅ Gestion des fournisseurs

### 5. Tableau de Bord
- ✅ Vue d'ensemble des statistiques
- ✅ Alertes actives (révisions, stocks faibles)
- ✅ Équipements par type et statut
- ✅ Prochaines formations

## 📋 Prérequis

- Go 1.18 ou supérieur
- SQLite3

## 🚀 Installation

### 1. Cloner le dépôt

```bash
git clone https://github.com/philideryck/appli_ssis.git
cd appli_ssis
```

### 2. Installer les dépendances

```bash
go mod download
```

### 3. Lancer l'application

```bash
go run main.go
```

L'application sera accessible sur **http://localhost:8080**

## 📁 Structure du Projet

```
appli_ssis/
├── main.go                     # Point d'entrée de l'application
├── go.mod                      # Dépendances Go
├── go.sum                      # Checksums des dépendances
├── database/
│   ├── db.go                  # Configuration SQLite
│   ├── migrations.go          # Création des tables
│   └── appli_ssis.db          # Base de données (généré automatiquement)
├── models/
│   ├── equipment.go           # Modèles pour équipements
│   ├── course.go              # Modèles pour formations
│   ├── person.go              # Modèles pour personnel
│   ├── stock.go               # Modèles pour stock
│   └── alert.go               # Modèles pour alertes
├── handlers/
│   ├── equipment_handler.go   # API équipements
│   ├── movement_handler.go    # API mouvements
│   ├── course_handler.go      # API formations
│   ├── person_handler.go      # API personnel
│   ├── stock_handler.go       # API stock
│   └── dashboard_handler.go   # API tableau de bord
├── services/
│   ├── alert_service.go       # Génération d'alertes
│   └── report_service.go      # Génération de rapports
├── static/
│   ├── css/
│   │   └── style.css          # Styles CSS
│   └── js/
│       ├── app.js             # Fonctions JavaScript globales
│       ├── equipment.js       # JS pour équipements
│       ├── movements.js       # JS pour mouvements
│       ├── courses.js         # JS pour cours
│       ├── planning.js        # JS pour planning
│       ├── persons.js         # JS pour personnel
│       └── stock.js           # JS pour stock
└── templates/
    ├── layout.html            # Template principal
    ├── dashboard.html         # Tableau de bord
    ├── equipment/
    │   ├── list.html          # Liste équipements
    │   └── movements.html     # Mouvements
    ├── courses/
    │   ├── list.html          # Liste cours
    │   └── planning.html      # Planning
    ├── persons/
    │   └── list.html          # Liste personnel
    └── stock/
        └── list.html          # Liste stock
```

## 🔌 API Endpoints

### Équipements
- `GET /api/equipments` - Liste tous les équipements
- `GET /api/equipments?id={id}` - Détails d'un équipement
- `POST /api/equipments` - Créer un équipement
- `PUT /api/equipments?id={id}` - Modifier un équipement
- `DELETE /api/equipments?id={id}` - Supprimer un équipement
- `GET /api/equipments/alerts` - Équipements nécessitant révision

### Mouvements
- `POST /api/movements` - Enregistrer un mouvement
- `GET /api/movements?equipment_id={id}` - Historique d'un équipement
- `GET /api/movements` - Tous les mouvements

### Formations
- `GET /api/courses` - Liste des cours
- `POST /api/courses` - Créer un cours
- `GET /api/sessions` - Sessions planifiées
- `POST /api/sessions` - Planifier une session
- `POST /api/participants` - Inscrire un participant
- `PUT /api/participants/attendance?id={id}` - Marquer présence

### Personnel
- `GET /api/persons` - Liste des personnes
- `POST /api/persons` - Ajouter une personne
- `GET /api/buildings` - Liste des bâtiments
- `GET /api/buildings/organigramme?building_id={id}` - Organigramme
- `POST /api/assignments` - Affecter une personne

### Stock
- `GET /api/stock` - Inventaire
- `POST /api/stock` - Ajouter un article
- `POST /api/stock/movements` - Mouvement de stock
- `GET /api/stock/alerts` - Articles sous seuil
- `GET /api/suppliers` - Liste fournisseurs
- `POST /api/suppliers` - Créer fournisseur

### Dashboard
- `GET /api/dashboard/stats` - Statistiques générales
- `GET /api/alerts` - Toutes les alertes actives

## 💾 Base de Données

L'application utilise SQLite3 avec les tables suivantes:

- **equipments** - Équipements de sécurité
- **equipment_movements** - Historique des mouvements
- **equipment_maintenance** - Maintenance
- **courses** - Catalogue de cours
- **course_sessions** - Sessions planifiées
- **participants** - Participants aux sessions
- **exercises** - Exercices d'évacuation
- **persons** - Personnel
- **buildings** - Bâtiments
- **building_assignments** - Affectations
- **stock_items** - Articles en stock
- **stock_movements** - Mouvements de stock
- **suppliers** - Fournisseurs
- **orders** - Commandes
- **users** - Utilisateurs système
- **alerts** - Alertes

## 🔔 Système d'Alertes

L'application génère automatiquement des alertes pour:
- Équipements nécessitant une révision (30 jours avant)
- Certifications arrivant à expiration
- Stock en dessous du seuil minimum

Les alertes sont vérifiées automatiquement toutes les 24 heures.

## 📊 Données de Démonstration

Au premier démarrage, l'application insère automatiquement des données de démonstration:
- 5 équipements variés
- 4 membres du personnel
- 3 cours de formation
- 1 bâtiment
- 4 articles de stock

## 🎨 Interface Utilisateur

L'interface est responsive et comprend:
- Navigation claire avec menus déroulants
- Tableaux triables et filtrables
- Formulaires modaux pour la création/modification
- Indicateurs visuels (badges colorés pour les statuts)
- Dashboard avec statistiques en temps réel

## 🛠️ Développement

### Lancer en mode développement

```bash
go run main.go
```

### Build de production

```bash
go build -o ssis main.go
./ssis
```

## 📝 Guide Utilisateur

### Ajouter un équipement
1. Aller sur "Matériel" > "Liste des équipements"
2. Cliquer sur "+ Ajouter un équipement"
3. Remplir le formulaire
4. Enregistrer

### Enregistrer un mouvement
1. Aller sur "Matériel" > "Mouvements"
2. Cliquer sur "+ Enregistrer un mouvement"
3. Sélectionner l'équipement et le type de mouvement
4. Enregistrer

### Planifier une formation
1. Aller sur "Formations" > "Planning"
2. Cliquer sur "+ Planifier une session"
3. Choisir le cours, la date et le lieu
4. Enregistrer

## 🔒 Sécurité

- Les données sont stockées localement dans SQLite
- Validation des entrées côté serveur
- Gestion des erreurs appropriée
- Protection contre les injections SQL via prepared statements

## 🤝 Contributions

Les contributions sont les bienvenues! N'hésitez pas à ouvrir une issue ou soumettre une pull request.

## 📄 Licence

Ce projet est sous licence MIT.

## 👨‍💻 Auteur

Développé avec ❤️ pour la gestion de sécurité incendie

## 📞 Support

Pour toute question ou problème, veuillez ouvrir une issue sur GitHub.

---

**Note**: Cette application est un outil de gestion administrative et ne remplace pas les formations et certifications officielles en matière de sécurité incendie.