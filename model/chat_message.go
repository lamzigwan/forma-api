package model

type ChatMessage struct {
	ID        int64    `gorm:"column:id;primaryKey;autoIncrement" json:"id"`  // 主键 ID
	UserID    int64    `gorm:"column:user_id" json:"-"`                       // 用户 ID
	Role      string   `gorm:"column:role" json:"role"`                       // 消息角色
	Content   string   `gorm:"column:content" json:"content"`                 // 消息内容
	Actions   []string `gorm:"column:actions;serializer:json" json:"actions"` // 执行动作摘要
	CreatedAt int64    `gorm:"column:created_at" json:"createdAt"`            // 创建时间戳
}

func (ChatMessage) TableName() string {
	return "forma.chat_messages"
}
