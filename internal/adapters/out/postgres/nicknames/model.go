package nicknames

type nicknameRecord struct {
	ID       int64  `gorm:"primaryKey;column:id"`
	Nickname string `gorm:"column:nickname"`
}

func (nicknameRecord) TableName() string {
	return "nicknames.nicknames"
}
