package models

import (
	"sun-panel/models/datatype"

	"gorm.io/gorm"
)

type ItemIcon struct {
	BaseModel
	// Text (not varchar) so an embedded data-URI favicon from a browser
	// bookmark export is not truncated on MySQL.
	IconJson string                    `gorm:"type:text" json:"-"`
	Icon     datatype.ItemIconIconInfo `gorm:"-" json:"icon"`
	Title    string                    `gorm:"type:varchar(255)" json:"title"`
	Url      string                    `gorm:"type:varchar(1000)" json:"url"`
	LanUrl   string                    `gorm:"type:varchar(1000)" json:"lanUrl"`
	// Additional named links for the same site, stored as JSON:
	// [{"name":"备用1","url":"https://...","lanUrl":""}]
	UrlsJson        string                 `gorm:"type:text" json:"-"`
	Urls            []datatype.ItemIconUrl `gorm:"-" json:"urls,omitempty"`
	Description     string                 `gorm:"type:varchar(1000)" json:"description"`
	ClickCount      int                    `gorm:"type:int(11);default:0" json:"clickCount"`
	TagsJson        string                 `gorm:"type:text" json:"-"`
	Tags            []string               `gorm:"-" json:"tags,omitempty"`
	OpenMethod      int                    `gorm:"type:tinyint(1)" json:"openMethod"`
	Sort            int                    `gorm:"type:int(11);index:idx_item_icon_user_group_sort,priority:3" json:"sort"`
	ItemIconGroupId int                    `gorm:"index:idx_item_icon_user_group_sort,priority:2" json:"itemIconGroupId"`
	UserId          uint                   `gorm:"index:idx_item_icon_user_group_sort,priority:1" json:"userId"`
	// Never serialized: the frontend/extension do not read item.user
	// (the extension even deletes it before sending a card back), and
	// it bloated every getListAll response with an empty user object.
	User User `json:"-"`
}

func (m *ItemIcon) DeleteByItemIconGroupIds(db *gorm.DB, userId uint, itemIconGroupIds []uint) (err error) {
	err = db.Delete(&ItemIcon{}, "item_icon_group_id in ? AND user_id=?", itemIconGroupIds, userId).Error
	return
}

func (m *ItemIcon) DeleteByUserId(db *gorm.DB, userId uint) (err error) {
	return db.Delete(&ItemIcon{}, "user_id=?", userId).Error
}
