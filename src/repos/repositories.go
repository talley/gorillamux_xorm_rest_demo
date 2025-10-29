package repos

import (
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
	"xorm.io/xorm"
)

type Product struct {
	ID        int64     `xorm:"pk autoincr 'id'" json:"id,omitempty"`
	CreatedAt time.Time `xorm:"created" json:"created_at,omitempty"`
	UpdatedAt time.Time `xorm:"updated" json:"updated_at,omitempty"`
	DeletedAt time.Time `xorm:"deleted" json:"deleted_at,omitempty"`
	Name      string    `xorm:"varchar(255) notnull" json:"name" binding:"required"`
	Price     float64   `xorm:"notnull" json:"price" binding:"required"`
	Available bool      `xorm:"notnull default(true)" json:"available"`
}

// TableName sets the table name for Product
func (Product) TableName() string {
	return "products"
}

var engine *xorm.Engine

// InitDB initializes the database connection
func InitDB() error {
	var err error
	// Connection string format: postgres://username:password@host:port/database?sslmode=disable
	dsn := "postgres://postgres:Iamsmart27!@localhost:5432/httprouterdemo?sslmode=disable"

	engine, err = xorm.NewEngine("postgres", dsn)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	// Test connection
	if err := engine.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	// Show SQL queries in console (optional, useful for debugging)
	engine.ShowSQL(true)

	// Sync the schema (creates table if not exists)
	if err := engine.Sync2(new(Product)); err != nil {
		return fmt.Errorf("failed to sync schema: %w", err)
	}

	log.Println("Database connected successfully")
	return nil
}

// Create - Insert a new product
func CreateProduct(product *Product) error {
	affected, err := engine.Insert(product)
	if err != nil {
		return fmt.Errorf("failed to create product: %w", err)
	}
	log.Printf("Created product with ID: %d (affected rows: %d)", product.ID, affected)
	return nil
}

// Read - Get a product by ID
func GetProductByID(id int64) (*Product, error) {
	product := &Product{ID: id}
	has, err := engine.Get(product)
	if err != nil {
		return nil, fmt.Errorf("failed to get product: %w", err)
	}
	if !has {
		return nil, fmt.Errorf("product with ID %d not found", id)
	}
	return product, nil
}

// Read - Get all products
func GetAllProducts() ([]Product, error) {
	var products []Product
	err := engine.Find(&products)
	if err != nil {
		return nil, fmt.Errorf("failed to get products: %w", err)
	}
	return products, nil
}

// Read - Get products with conditions
func GetProductsByCondition(available bool, minPrice float64) ([]Product, error) {
	var products []Product
	err := engine.Where("available = ? AND price >= ?", available, minPrice).Find(&products)
	if err != nil {
		return nil, fmt.Errorf("failed to get products: %w", err)
	}
	return products, nil
}

// Update - Update a product
func UpdateProduct(product *Product) error {
	affected, err := engine.ID(product.ID).Update(product)
	if err != nil {
		return fmt.Errorf("failed to update product: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("no product found with ID %d", product.ID)
	}
	log.Printf("Updated product ID: %d (affected rows: %d)", product.ID, affected)
	return nil
}

// Update - Update specific columns
func UpdateProductColumns(id int64, cols map[string]interface{}) error {
	affected, err := engine.Table(new(Product)).ID(id).Update(cols)
	if err != nil {
		return fmt.Errorf("failed to update product: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("no product found with ID %d", id)
	}
	log.Printf("Updated product ID: %d (affected rows: %d)", id, affected)
	return nil
}

// Delete - Soft delete a product (sets DeletedAt)
func SoftDeleteProduct(id int64) error {
	product := &Product{ID: id}
	affected, err := engine.ID(id).Delete(product)
	if err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("no product found with ID %d", id)
	}
	log.Printf("Soft deleted product ID: %d", id)
	return nil
}

// Delete - Hard delete a product (permanently removes from database)
func HardDeleteProduct(id int64) error {
	product := &Product{ID: id}
	affected, err := engine.ID(id).Unscoped().Delete(product)
	if err != nil {
		return fmt.Errorf("failed to hard delete product: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("no product found with ID %d", id)
	}
	log.Printf("Hard deleted product ID: %d", id)
	return nil
}

func main2() {
	// Initialize database
	if err := InitDB(); err != nil {
		log.Fatal(err)
	}
	defer engine.Close()

	// Example: Create
	product := &Product{
		Name:      "Laptop",
		Price:     999.99,
		Available: true,
	}
	if err := CreateProduct(product); err != nil {
		log.Printf("Error creating product: %v", err)
	}

	// Example: Read by ID
	if found, err := GetProductByID(product.ID); err != nil {
		log.Printf("Error getting product: %v", err)
	} else {
		fmt.Printf("Found product: %+v\n", found)
	}

	// Example: Get all products
	if products, err := GetAllProducts(); err != nil {
		log.Printf("Error getting all products: %v", err)
	} else {
		fmt.Printf("All products: %+v\n", products)
	}

	// Example: Update
	product.Price = 899.99
	product.Name = "Gaming Laptop"
	if err := UpdateProduct(product); err != nil {
		log.Printf("Error updating product: %v", err)
	}

	// Example: Update specific columns
	if err := UpdateProductColumns(product.ID, map[string]interface{}{
		"available": false,
	}); err != nil {
		log.Printf("Error updating columns: %v", err)
	}

	// Example: Soft delete
	if err := SoftDeleteProduct(product.ID); err != nil {
		log.Printf("Error deleting product: %v", err)
	}
}
