package models

import "time"

type Category struct {
	Id          uint      `gorm:"primaryKey;autoIncrement;column:Id" json:"id"`
	Name        string    `gorm:"size:100;column:Name" json:"name"`
	Slug        string    `gorm:"size:100;column:Slug" json:"slug"`
	Description string    `gorm:"column:Description" json:"description"`
	CreatedBy   string    `gorm:"size:100;column:Created_By" json:"created_by"`
	CreatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP;column:Created_At" json:"created_at"`
	UpdatedBy   string    `gorm:"size:100;column:Updated_By" json:"updated_by"`
	UpdatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP;column:Updated_At" json:"updated_at"`
}

func (Category) TableName() string {
	return "mg_Categories"
}

type Product struct {
	Id          uint      `gorm:"primaryKey;autoIncrement;column:Id" json:"id"`
	Name        string    `gorm:"size:150;column:Name" json:"name"`
	Description string    `gorm:"column:Description" json:"description"`
	Price       float64   `gorm:"type:decimal(10,2);column:Price" json:"price"`
	CategoryId  uint      `gorm:"column:CategoryId" json:"category_id"`
	Brand       string    `gorm:"size:100;column:Brand" json:"brand"`
	IsActive    bool      `gorm:"default:true;column:IsActive" json:"is_active"`
	CreatedBy   string    `gorm:"size:100;column:Created_By" json:"created_by"`
	CreatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP;column:Created_At" json:"created_at"`
	UpdatedBy   string    `gorm:"size:100;column:Updated_By" json:"updated_by"`
	UpdatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP;column:Updated_At" json:"updated_at"`

	Category    Category         `gorm:"foreignKey:CategoryId;references:Id" json:"category,omitempty"`
	Variants    []ProductVariant `gorm:"foreignKey:ProductId" json:"variants,omitempty"`
	Images      []ProductImage   `gorm:"foreignKey:ProductId" json:"images,omitempty"`
}

func (Product) TableName() string {
	return "mg_Products"
}

type ProductVariant struct {
	Id        uint      `gorm:"primaryKey;autoIncrement;column:Id" json:"id"`
	ProductId uint      `gorm:"column:ProductId" json:"product_id"`
	Size      string    `gorm:"size:20;column:Size" json:"size"`
	Color     string    `gorm:"size:50;column:Color" json:"color"`
	Stock     int       `gorm:"column:Stock" json:"stock"`
	SKU       string    `gorm:"size:100;column:SKU" json:"sku"`
	CreatedBy string    `gorm:"size:100;column:Created_By" json:"created_by"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP;column:Created_At" json:"created_at"`
	UpdatedBy string    `gorm:"size:100;column:Updated_By" json:"updated_by"`
	UpdatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP;column:Updated_At" json:"updated_at"`
}

func (ProductVariant) TableName() string {
	return "mg_ProductVariants"
}

type ProductImage struct {
	Id        uint      `gorm:"primaryKey;autoIncrement;column:Id" json:"id"`
	ProductId uint      `gorm:"column:ProductId" json:"product_id"`
	ImageUrl  string    `gorm:"column:ImageUrl" json:"image_url"`
	IsPrimary bool      `gorm:"default:false;column:IsPrimary" json:"is_primary"`
	CreatedBy string    `gorm:"size:100;column:Created_By" json:"created_by"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP;column:Created_At" json:"created_at"`
	UpdatedBy string    `gorm:"size:100;column:Updated_By" json:"updated_by"`
	UpdatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP;column:Updated_At" json:"updated_at"`
}

func (ProductImage) TableName() string {
	return "mg_ProductImages"
}
