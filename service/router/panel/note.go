package panel

import (
	"sun-panel/api/api_v1"
	"sun-panel/api/api_v1/middleware"

	"github.com/gin-gonic/gin"
)

func InitNote(router *gin.RouterGroup) {
	note := api_v1.ApiGroupApp.ApiPanel.Note
	r := router.Group("", middleware.LoginInterceptor)
	{
		r.POST("/panel/note/getList", note.GetList)
		r.POST("/panel/note/edit", note.Edit)
		r.POST("/panel/note/deletes", note.Deletes)
	}
}
