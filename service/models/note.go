package models

import "gorm.io/gorm"

// Note is a private quick note owned by one user. Notes are only exposed
// through login-protected routes and every query is scoped by UserId.
type Note struct {
	BaseModel
	Title   string `gorm:"type:varchar(255)" json:"title"`
	Content string `gorm:"type:text" json:"content"`
	Pinned  bool   `gorm:"default:false;index" json:"pinned"`
	UserId  uint   `gorm:"index" json:"userId"`
}

func (m *Note) DeleteByUserId(db *gorm.DB, userId uint) error {
	return db.Delete(&Note{}, "user_id = ?", userId).Error
}
