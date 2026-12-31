package panel

import (
	"strings"
	"sun-panel/api/api_v1/common/apiData/commonApiStructs"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/api/api_v1/common/base"
	"sun-panel/global"
	"sun-panel/models"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type Note struct{}

const (
	noteTitleMaxRunes   = 255
	noteContentMaxRunes = 50000
)

func (a *Note) GetList(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	notes := []models.Note{}
	if err := global.Db.
		Where("user_id = ?", userInfo.ID).
		Order("pinned DESC, updated_at DESC, id DESC").
		Find(&notes).Error; err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	apiReturn.SuccessListData(c, notes, int64(len(notes)))
}

func (a *Note) Edit(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	req := models.Note{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	req.Title = strings.TrimSpace(req.Title)
	if utf8.RuneCountInString(req.Title) > noteTitleMaxRunes {
		apiReturn.Error(c, "Note title is too long")
		return
	}
	if utf8.RuneCountInString(req.Content) > noteContentMaxRunes {
		apiReturn.Error(c, "Note content is too long")
		return
	}
	req.UserId = userInfo.ID

	if req.ID == 0 {
		if err := global.Db.Create(&req).Error; err != nil {
			apiReturn.ErrorDatabase(c, err.Error())
			return
		}
		apiReturn.SuccessData(c, req)
		return
	}

	result := global.Db.Model(&models.Note{}).
		Where("id = ? AND user_id = ?", req.ID, userInfo.ID).
		Updates(map[string]interface{}{
			"title":   req.Title,
			"content": req.Content,
			"pinned":  req.Pinned,
		})
	if result.Error != nil {
		apiReturn.ErrorDatabase(c, result.Error.Error())
		return
	}
	if result.RowsAffected == 0 {
		// The note may exist with identical values; verify ownership before
		// treating a no-op update as not found.
		var existing models.Note
		if err := global.Db.Where("id = ? AND user_id = ?", req.ID, userInfo.ID).First(&existing).Error; err != nil {
			apiReturn.ErrorDataNotFound(c)
			return
		}
		apiReturn.SuccessData(c, existing)
		return
	}

	var saved models.Note
	if err := global.Db.Where("id = ? AND user_id = ?", req.ID, userInfo.ID).First(&saved).Error; err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, saved)
}

func (a *Note) Deletes(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	req := commonApiStructs.RequestDeleteIds[uint]{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	if len(req.Ids) == 0 {
		apiReturn.Success(c)
		return
	}
	if err := global.Db.Delete(&models.Note{}, "id IN ? AND user_id = ?", req.Ids, userInfo.ID).Error; err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	apiReturn.Success(c)
}
