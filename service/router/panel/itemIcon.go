package panel

import (
	"sun-panel/api/api_v1"
	"sun-panel/api/api_v1/middleware"

	"github.com/gin-gonic/gin"
)

func InitItemIcon(router *gin.RouterGroup) {
	itemIcon := api_v1.ApiGroupApp.ApiPanel.ItemIcon
	r := router.Group("", middleware.LoginInterceptor)
	{
		r.POST("/panel/itemIcon/edit", itemIcon.Edit)
		r.POST("/panel/itemIcon/deletes", itemIcon.Deletes)
		r.POST("/panel/itemIcon/saveSort", itemIcon.SaveSort)
		r.POST("/panel/itemIcon/addMultiple", itemIcon.AddMultiple)
		r.POST("/panel/itemIcon/getSiteFavicon", itemIcon.GetSiteFavicon)
		r.POST("/panel/itemIcon/getSiteFaviconCandidates", itemIcon.GetSiteFaviconCandidates)
		r.POST("/panel/itemIcon/downloadSiteFavicon", itemIcon.DownloadSiteFavicon)
		r.POST("/panel/itemIcon/getIconColors", itemIcon.GetIconColors)
		r.POST("/panel/itemIcon/getSiteTitle", itemIcon.GetSiteTitle)
		r.POST("/panel/itemIcon/checkDuplicate", itemIcon.CheckDuplicate)
		r.POST("/panel/itemIcon/fillMissingIcons", itemIcon.FillMissingIcons)
		r.POST("/panel/itemIcon/checkLinks", itemIcon.CheckLinks)
		r.POST("/panel/itemIcon/recordClick", itemIcon.RecordClick)
		r.POST("/panel/itemIcon/duplicateGroups", itemIcon.DuplicateGroups)
		r.POST("/panel/itemIcon/mergeDuplicates", itemIcon.MergeDuplicates)
		r.POST("/panel/itemIcon/searchSucaiIcons", itemIcon.SearchSucaiIcons)
		r.POST("/panel/itemIcon/saveSucaiIcon", itemIcon.SaveSucaiIcon)
		r.POST("/panel/itemIcon/searchIcons8Icons", itemIcon.SearchIcons8Icons)
		r.POST("/panel/itemIcon/searchIconifyIcons", itemIcon.SearchIconifyIcons)
		r.POST("/panel/itemIcon/searchFlaticonIcons", itemIcon.SearchFlaticonIcons)
		r.POST("/panel/itemIcon/flaticonKeyStatus", itemIcon.FlaticonKeyStatus)
		r.POST("/panel/itemIcon/setFlaticonKey", itemIcon.SetFlaticonKey)
	}

	// 公开模式
	rPublic := router.Group("", middleware.PublicModeInterceptor)
	{
		rPublic.POST("/panel/itemIcon/getListByGroupId", itemIcon.GetListByGroupId)
	}
}
