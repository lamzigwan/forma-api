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
	ID                int64      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Kind              RecordKind `gorm:"column:kind" json:"kind"`
	Kilograms         float64    `gorm:"column:kilograms" json:"kilograms,omitempty"`
	Exercise          string     `gorm:"column:exercise" json:"exercise,omitempty"`
	SetCount          int16      `gorm:"column:set_count" json:"setCount,omitempty"`
	RepetitionsPerSet int16      `gorm:"column:repetitions_per_set" json:"repetitionsPerSet,omitempty"`
	LoadKilograms     *float64   `gorm:"column:load_kilograms" json:"loadKilograms,omitempty"`
	Meal              MealKind   `gorm:"column:meal" json:"meal,omitempty"`
	Description       string     `gorm:"column:description" json:"description,omitempty"`
	RecordedAt        int64      `gorm:"column:recorded_at" json:"recordedAt"`
}

func (Record) TableName() string {
	return "setline.records"
}
