package model

type MemoryCategory int16

const (
	MemoryGoal       MemoryCategory = 1 // 目标与阶段
	MemoryBody       MemoryCategory = 2 // 身体数据
	MemoryDiet       MemoryCategory = 3 // 饮食计划
	MemoryTraining   MemoryCategory = 4 // 训练计划
	MemoryPreference MemoryCategory = 5 // 偏好与伤病
)

type Memory struct {
	ID        int64          `gorm:"column:id;primaryKey;autoIncrement" json:"id"`            // 主键 ID
	UserID    int64          `gorm:"column:user_id" json:"-"`                                 // 用户 ID
	Category  MemoryCategory `gorm:"column:category" json:"category"`                         // 记忆分类
	Content   string         `gorm:"column:content" json:"content"`                           // 记忆内容
	UpdatedAt int64          `gorm:"column:updated_at;autoUpdateTime:false" json:"updatedAt"` // 更新时间戳
}

func (Memory) TableName() string {
	return "forma.memories"
}
