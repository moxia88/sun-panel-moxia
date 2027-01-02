package middleware

import (
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/global"
	"sun-panel/models"

	"github.com/gin-gonic/gin"
)

// resolveSessionUser returns the user for a client token, falling back to
// the persisted session table when the in-memory cache misses (e.g. after
// a container restart), so logins survive restarts for 30 days.
func resolveSessionUser(cToken string) (models.User, bool) {
	if token, ok := global.CUserToken.Get(cToken); ok && token != "" {
		if userInfo, success := global.UserToken.Get(token); success {
			if userInfo.ID != 0 && userInfo.Status == 1 {
				return userInfo, true
			}
			// Cached copy is disabled/invalid: evict it and fall through
			// to the database checks below instead of trusting the cache.
			global.UserToken.Delete(token)
		}
		mUser := models.User{}
		if info, err := mUser.GetUserInfoByToken(token); err == nil && info.ID != 0 && info.Status == 1 {
			global.UserToken.SetDefault(info.Token, info)
			return info, true
		}
	}
	userId, ok := models.FindUserSession(cToken)
	if !ok {
		return models.User{}, false
	}
	mUser := models.User{}
	info, err := mUser.GetUserInfoByUid(userId)
	if err != nil || info.ID == 0 || info.Status != 1 {
		return models.User{}, false
	}
	if info.Token != "" {
		global.CUserToken.SetDefault(cToken, info.Token)
		global.UserToken.SetDefault(info.Token, info)
	}
	return info, true
}

func LoginInterceptor(c *gin.Context) {

	// 继续执行后续的操作，再回来
	// c.Next()

	// 获得token
	cToken := c.GetHeader("token")

	// 没有token信息视为未登录
	if cToken == "" {
		apiReturn.ErrorByCode(c, 1000)
		c.Abort() // 终止执行后续的操作，一般配合return使用
		return
	}

	if userInfo, ok := resolveSessionUser(cToken); ok {
		c.Set("userInfo", userInfo)
		return
	}
	apiReturn.ErrorByCode(c, 1001)
	c.Abort()
}

// 不验证缓存直接验证库省去没有缓存每次都要手动登录的问题
func LoginInterceptorDev(c *gin.Context) {

	// 获得token
	token := c.GetHeader("token")
	mUser := models.User{}

	// 去库中查询是否存在该用户；否则返回错误
	if info, err := mUser.GetUserInfoByToken(token); err != nil || info.ID == 0 {
		apiReturn.ErrorCode(c, 1001, global.Lang.Get("login.err_token_expire"), nil)
		c.Abort()
		return
	} else {
		// 通过
		// 设置当前用户信息
		c.Set("userInfo", info)
	}
}
