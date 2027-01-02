package middleware

import (
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/api/api_v1/common/base"
	"sun-panel/global"
	"sun-panel/lib/cmn/systemSetting"
	"sun-panel/models"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// Public-user lookups are cached briefly; every guest request used to
// hit the database (and unmarshal the system setting) again.
var publicUserCache struct {
	sync.Mutex
	userID  uint
	user    models.User
	expires time.Time
}

// 公开访问模式（访客模式）
// [有token将自动登录，无token/过期将使用公开账号，不可以与LoginInterceptor一起使用]
func PublicModeInterceptor(c *gin.Context) {

	// 获得token
	cToken := c.GetHeader("token")
	token := ""

	// 没有token信息视为未登录
	if cToken != "" {
		if userInfo, ok := resolveSessionUser(cToken); ok {
			c.Set("userInfo", userInfo)
			return
		}
	}

	// 获取公开账号的信息
	var userId *uint
	if err := global.SystemSetting.GetValueByInterface(systemSetting.PANEL_PUBLIC_USER_ID, &userId); err == nil && userId != nil {
		userInfo := models.User{}
		publicUserCache.Lock()
		if publicUserCache.userID == *userId && time.Now().Before(publicUserCache.expires) {
			userInfo = publicUserCache.user
			publicUserCache.Unlock()
		} else {
			publicUserCache.Unlock()
			if err := global.Db.First(&userInfo, "id=?", userId).Error; err != nil {
				apiReturn.ErrorCode(c, 1001, global.Lang.Get("login.err_token_expire"), nil)
				c.Abort()
				return
			}
			publicUserCache.Lock()
			publicUserCache.userID = *userId
			publicUserCache.user = userInfo
			publicUserCache.expires = time.Now().Add(60 * time.Second)
			publicUserCache.Unlock()
		}
		c.Set("userInfo", userInfo)
		c.Set(base.GIN_GET_VISIT_MODE, base.VISIT_MODE_PUBLIC)
		return
	} else {
		global.Logger.Debug("访客用户不存在:", userId, " ", token)
		apiReturn.ErrorCode(c, 1001, global.Lang.Get("login.err_token_expire"), nil)
		c.Abort()
		return
	}

}
