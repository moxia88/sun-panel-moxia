package models

import (
	"crypto/sha256"
	"encoding/hex"
	"time"
)

// UserSession persists a login session so restarting the container does
// not log everyone out. Only the SHA-256 hash of the client token is
// stored. Sessions last 30 days and slide forward on use.
type UserSession struct {
	BaseModel
	TokenHash string    `gorm:"type:varchar(64);uniqueIndex" json:"-"`
	UserId    uint      `gorm:"index" json:"userId"`
	ExpiresAt time.Time `gorm:"index" json:"expiresAt"`
}

const SessionLifetime = 30 * 24 * time.Hour

func sessionTokenHash(cToken string) string {
	sum := sha256.Sum256([]byte(cToken))
	return hex.EncodeToString(sum[:])
}

func CreateUserSession(cToken string, userId uint) error {
	// Opportunistic cleanup of expired sessions.
	Db.Where("expires_at < ?", time.Now()).Delete(&UserSession{})
	return Db.Create(&UserSession{
		TokenHash: sessionTokenHash(cToken),
		UserId:    userId,
		ExpiresAt: time.Now().Add(SessionLifetime),
	}).Error
}

// FindUserSession returns the session's user id, sliding expiry forward
// when less than half the lifetime remains.
func FindUserSession(cToken string) (uint, bool) {
	var session UserSession
	if err := Db.Where("token_hash = ?", sessionTokenHash(cToken)).First(&session).Error; err != nil {
		return 0, false
	}
	if time.Now().After(session.ExpiresAt) {
		Db.Delete(&session)
		return 0, false
	}
	if time.Until(session.ExpiresAt) < SessionLifetime/2 {
		Db.Model(&session).Update("expires_at", time.Now().Add(SessionLifetime))
	}
	return session.UserId, true
}

func DeleteUserSession(cToken string) {
	Db.Where("token_hash = ?", sessionTokenHash(cToken)).Delete(&UserSession{})
}

func DeleteUserSessionsByUserId(userId uint) {
	Db.Where("user_id = ?", userId).Delete(&UserSession{})
}
