package model

type ChatMessage struct {
	ID        int64    `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Role      string   `gorm:"column:role" json:"role"`
	Content   string   `gorm:"column:content" json:"content"`
	Actions   []string `gorm:"column:actions;serializer:json" json:"actions"`
	CreatedAt int64    `gorm:"column:created_at" json:"createdAt"`
}

func (ChatMessage) TableName() string {
	return "forma.chat_messages"
}
