package global

import "sun-panel/models"

// RevokeUserSessions makes every existing login of a user stop working
// immediately: persisted sessions are deleted and both token caches are
// purged of that user's entries. Call it after a password change, an
// admin edit (rename / role change / password reset) and user deletion,
// so a disabled, demoted or renamed account cannot keep using a cached
// session with its old identity or role. oldToken is the user's token
// before the change (may be empty); cache entries are also matched by
// user id / token value so stale entries under other keys are removed.
func RevokeUserSessions(userID uint, oldToken string) {
	models.DeleteUserSessionsByUserId(userID)
	if UserToken != nil {
		if oldToken != "" {
			UserToken.Delete(oldToken)
		}
		UserToken.DeleteWhere(func(_ string, user models.User) bool {
			return user.ID == userID
		})
	}
	if CUserToken != nil && oldToken != "" {
		CUserToken.DeleteWhere(func(_ string, token string) bool {
			return token == oldToken
		})
	}
}
