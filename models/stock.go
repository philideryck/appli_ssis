package models

import "time"

// StockItem représente un article en stock
type StockItem struct {
	ID           int       `json:"id"`
	Name         string    `json:"name"`
	Category     string    `json:"category"`
	Quantity     int       `json:"quantity"`
	Unit         string    `json:"unit"`
	MinThreshold int       `json:"min_threshold"`
	Location     string    `json:"location"`
	CreatedAt    time.Time `json:"created_at"`
}

// StockMovement représente un mouvement de stock
type StockMovement struct {
	ID           int       `json:"id"`
	ItemID       int       `json:"item_id"`
	MovementType string    `json:"movement_type"`
	Quantity     int       `json:"quantity"`
	Date         time.Time `json:"date"`
	Notes        string    `json:"notes"`
	UserID       int       `json:"user_id"`
}

// Supplier représente un fournisseur
type Supplier struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Contact   string    `json:"contact"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Address   string    `json:"address"`
	CreatedAt time.Time `json:"created_at"`
}

// Order représente une commande
type Order struct {
	ID           int       `json:"id"`
	SupplierID   int       `json:"supplier_id"`
	OrderDate    time.Time `json:"order_date"`
	DeliveryDate time.Time `json:"delivery_date"`
	Status       string    `json:"status"`
	TotalAmount  float64   `json:"total_amount"`
}
