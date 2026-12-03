package model

type User struct {
	ID           int64  `gorm:"column:id;primaryKey;autoIncrement" json:"id"` // 主键 ID
	Username     string `gorm:"column:username" json:"username"`              // 登录账号
	DisplayName  string `gorm:"column:display_name" json:"displayName"`       // 显示名称
	PasswordHash string `gorm:"column:password_hash" json:"-"`                // 密码哈希
	CreatedAt    int64  `gorm:"column:created_at" json:"createdAt"`           // 创建时间戳
}

func (User) TableName() string {
	return "forma.users"
}
