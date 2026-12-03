package model

type User struct {
	ID           int64  `gorm:"column:id;primaryKey;autoIncrement"` // 主键 ID
	Username     string `gorm:"column:username"`                    // 登录账号
	DisplayName  string `gorm:"column:display_name"`                // 显示名称
	PasswordHash string `gorm:"column:password_hash"`               // 密码哈希
}

func (User) TableName() string {
	return "forma.users"
}
