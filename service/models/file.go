package models

type File struct {
	BaseModel
	Src      string `json:"src"`
	UserId   uint   `gorm:"index:idx_file_user_created,priority:1" json:"userId"`
	FileName string `json:"fileName" gorm:"varchar(255)"` // 文件名
	Method   int    `gorm:"int(5)" json:"method"`         // 上传方式
	Ext      string `gorm:"varchar(255)" json:"ext"`      // 扩展名
}

// 添加一个文件记录。同一用户已有相同 Src 的记录时直接复用，不再插新行
// （图标内容寻址落盘后，重复获取同一图标会命中这里）。复用只限同一
// 用户：文件记录按用户隔离，不能借用他人的行。
func (m *File) AddFile(userId uint, fileName, ext, src string) (File, error) {
	var existing File
	if err := Db.Where("user_id=? AND src=?", userId, src).First(&existing).Error; err == nil {
		return existing, nil
	}
	file := File{
		UserId:   userId,
		FileName: fileName,
		Src:      src,
		Ext:      ext,
	}
	err := Db.Create(&file).Error

	return file, err
}
