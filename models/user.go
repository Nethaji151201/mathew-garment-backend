package models

import "time"

type User struct {
	Id           uint      `gorm:"primaryKey;autoIncrement;column:Id" json:"id"`
	Name         string    `gorm:"size:100;column:Name" json:"name"`
	Email        string    `gorm:"size:150;uniqueIndex;column:Email" json:"email"`
	PasswordHash string    `gorm:"size:255;column:PasswordHash" json:"-"`
	Phone        string    `gorm:"size:20;column:Phone" json:"phone"`
	IsActive     bool      `gorm:"default:true;column:IsActive" json:"is_active"`
	CreatedBy    string    `gorm:"size:100;column:Created_By" json:"created_by"`
	CreatedAt    time.Time `gorm:"default:CURRENT_TIMESTAMP;column:Created_At" json:"created_at"`
	UpdatedBy    string    `gorm:"size:100;column:Updated_By" json:"updated_by"`
	UpdatedAt    time.Time `gorm:"default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP;column:Updated_At" json:"updated_at"`
}

func (User) TableName() string {
	return "mg_Users"
}

type LoginHistory struct {
	Id         uint       `gorm:"primaryKey;autoIncrement;column:Id" json:"id"`
	UserId     uint       `gorm:"column:UserId" json:"user_id"`
	Token      string     `gorm:"size:255;column:Token" json:"token"`
	LoginTime  time.Time  `gorm:"column:LoginTime" json:"login_time"`
	LogoutTime *time.Time `gorm:"column:LogoutTime" json:"logout_time"`
	ExpiryTime time.Time  `gorm:"column:ExpiryTime" json:"expiry_time"`
	IpAddress  string     `gorm:"size:50;column:IpAddress" json:"ip_address"`
	UserAgent  string     `gorm:"column:UserAgent" json:"user_agent"`
	CreatedBy  string     `gorm:"size:100;column:Created_By" json:"created_by"`
	CreatedAt  time.Time  `gorm:"default:CURRENT_TIMESTAMP;column:Created_At" json:"created_at"`
	UpdatedBy  string     `gorm:"size:100;column:Updated_By" json:"updated_by"`
	UpdatedAt  time.Time  `gorm:"default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP;column:Updated_At" json:"updated_at"`

	User       User       `gorm:"foreignKey:UserId;references:Id" json:"user,omitempty"`
}

func (LoginHistory) TableName() string {
	return "mg_LoginHistory"
}

type SearchLog struct {
	Id         uint      `gorm:"primaryKey;autoIncrement;column:Id" json:"id"`
	UserId     *uint     `gorm:"column:UserId" json:"user_id"`
	SearchText string    `gorm:"size:255;column:SearchText" json:"search_text"`
	CreatedBy  string    `gorm:"size:100;column:Created_By" json:"created_by"`
	CreatedAt  time.Time `gorm:"default:CURRENT_TIMESTAMP;column:Created_At" json:"created_at"`
	UpdatedBy  string    `gorm:"size:100;column:Updated_By" json:"updated_by"`
	UpdatedAt  time.Time `gorm:"default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP;column:Updated_At" json:"updated_at"`
}

func (SearchLog) TableName() string {
	return "mg_SearchLogs"
}
