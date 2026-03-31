package models

import "time"

type Cart struct {
	Id        uint      `gorm:"primaryKey;autoIncrement;column:Id" json:"id"`
	UserId    uint      `gorm:"column:UserId" json:"user_id"`
	CreatedBy string    `gorm:"size:100;column:Created_By" json:"created_by"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP;column:Created_At" json:"created_at"`
	UpdatedBy string    `gorm:"size:100;column:Updated_By" json:"updated_by"`
	UpdatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP;column:Updated_At" json:"updated_at"`

	User  User       `gorm:"foreignKey:UserId;references:Id" json:"user,omitempty"`
	Items []CartItem `gorm:"foreignKey:CartId" json:"items,omitempty"`
}

func (Cart) TableName() string {
	return "mg_Cart"
}

type CartItem struct {
	Id               uint      `gorm:"primaryKey;autoIncrement;column:Id" json:"id"`
	CartId           uint      `gorm:"column:CartId" json:"cart_id"`
	ProductVariantId uint      `gorm:"column:ProductVariantId" json:"product_variant_id"`
	Quantity         int       `gorm:"column:Quantity" json:"quantity"`
	CreatedBy        string    `gorm:"size:100;column:Created_By" json:"created_by"`
	CreatedAt        time.Time `gorm:"default:CURRENT_TIMESTAMP;column:Created_At" json:"created_at"`
	UpdatedBy        string    `gorm:"size:100;column:Updated_By" json:"updated_by"`
	UpdatedAt        time.Time `gorm:"default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP;column:Updated_At" json:"updated_at"`

	ProductVariant   ProductVariant `gorm:"foreignKey:ProductVariantId;references:Id" json:"product_variant,omitempty"`
}

func (CartItem) TableName() string {
	return "mg_CartItems"
}

type Wishlist struct {
	Id        uint      `gorm:"primaryKey;autoIncrement;column:Id" json:"id"`
	UserId    uint      `gorm:"column:UserId" json:"user_id"`
	ProductId uint      `gorm:"column:ProductId" json:"product_id"`
	CreatedBy string    `gorm:"size:100;column:Created_By" json:"created_by"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP;column:Created_At" json:"created_at"`
	UpdatedBy string    `gorm:"size:100;column:Updated_By" json:"updated_by"`
	UpdatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP;column:Updated_At" json:"updated_at"`

	User    User    `gorm:"foreignKey:UserId;references:Id" json:"user,omitempty"`
	Product Product `gorm:"foreignKey:ProductId;references:Id" json:"product,omitempty"`
}

func (Wishlist) TableName() string {
	return "mg_Wishlist"
}

type Order struct {
	Id          uint      `gorm:"primaryKey;autoIncrement;column:Id" json:"id"`
	UserId      uint      `gorm:"column:UserId" json:"user_id"`
	TotalAmount float64   `gorm:"type:decimal(10,2);column:TotalAmount" json:"total_amount"`
	Status      string    `gorm:"size:50;column:Status" json:"status"`
	CreatedBy   string    `gorm:"size:100;column:Created_By" json:"created_by"`
	CreatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP;column:Created_At" json:"created_at"`
	UpdatedBy   string    `gorm:"size:100;column:Updated_By" json:"updated_by"`
	UpdatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP;column:Updated_At" json:"updated_at"`

	User User `gorm:"foreignKey:UserId;references:Id" json:"user,omitempty"`
}

func (Order) TableName() string {
	return "mg_Orders"
}
