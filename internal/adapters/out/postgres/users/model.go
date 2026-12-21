package users

type userRecord struct {
	ID   int64  `gorm:"primaryKey;column:id"`
	Name string `gorm:"column:name"`
}

func (userRecord) TableName() string {
	return "users.users"
}
