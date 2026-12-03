package model

type RecordKind int16

const (
	RecordWeight    RecordKind = 1 // 体重
	RecordTraining  RecordKind = 2 // 训练
	RecordNutrition RecordKind = 3 // 饮食
)

type MealKind int16

const (
	MealBreakfast MealKind = 1 // 早餐
	MealLunch     MealKind = 2 // 午餐
	MealDinner    MealKind = 3 // 晚餐
	MealSnack     MealKind = 4 // 加餐
)

type Record struct {
	ID                int64      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`                  // 主键 ID
	UserID            int64      `gorm:"column:user_id" json:"-"`                                       // 用户 ID
	Kind              RecordKind `gorm:"column:kind" json:"kind"`                                       // 记录类型
	Kilograms         float64    `gorm:"column:kilograms" json:"kilograms,omitempty"`                   // 体重
	Exercise          string     `gorm:"column:exercise" json:"exercise,omitempty"`                     // 训练动作
	SetCount          int16      `gorm:"column:set_count" json:"setCount,omitempty"`                    // 组数
	RepetitionsPerSet int16      `gorm:"column:repetitions_per_set" json:"repetitionsPerSet,omitempty"` // 每组次数
	LoadKilograms     *float64   `gorm:"column:load_kilograms" json:"loadKilograms,omitempty"`          // 负重
	Meal              MealKind   `gorm:"column:meal" json:"meal,omitempty"`                             // 餐次
	Description       string     `gorm:"column:description" json:"description,omitempty"`               // 饮食内容
	RecordedAt        int64      `gorm:"column:recorded_at" json:"recordedAt"`                          // 记录时间戳
}

func (Record) TableName() string {
	return "forma.records"
}
