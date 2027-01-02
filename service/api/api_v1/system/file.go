package system

import (
	"fmt"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sun-panel/api/api_v1/common/apiData/commonApiStructs"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/api/api_v1/common/base"
	"sun-panel/global"
	"sun-panel/lib/cmn"
	"sun-panel/models"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"gorm.io/gorm"
)

type FileApi struct{}

func (a *FileApi) UploadImg(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	configUpload := global.Config.GetValueString("base", "source_path")
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 32<<20)
	f, err := c.FormFile("imgfile")
	if err != nil {
		apiReturn.ErrorByCode(c, 1300)
		return
	} else {
		fileExt := strings.ToLower(path.Ext(f.Filename))
		agreeExts := []string{
			".png",
			".jpg",
			".gif",
			".jpeg",
			".webp",
			".svg",
			".ico",
		}

		if !cmn.InArray(agreeExts, fileExt) || f.Size > 20<<20 {
			apiReturn.ErrorByCode(c, 1301)
			return
		}
		fileName := cmn.Md5(fmt.Sprintf("%s%s", f.Filename, time.Now().String()))
		fildDir := fmt.Sprintf("%s/%d/%d/%d/", configUpload, time.Now().Year(), time.Now().Month(), time.Now().Day())
		if err := os.MkdirAll(fildDir, os.ModePerm); err != nil {
			apiReturn.Error(c, "upload failed: "+err.Error())
			return
		}
		filepath := fmt.Sprintf("%s%s%s", fildDir, fileName, fileExt)
		if err := c.SaveUploadedFile(f, filepath); err != nil {
			apiReturn.Error(c, "upload failed: "+err.Error())
			return
		}

		// 像数据库添加记录
		mFile := models.File{}
		if _, err := mFile.AddFile(userInfo.ID, f.Filename, fileExt, filepath); err != nil {
			os.Remove(filepath)
			apiReturn.ErrorDatabase(c, err.Error())
			return
		}
		apiReturn.SuccessData(c, gin.H{
			"imageUrl": normalizeWebPath(filepath),
		})
	}
}

func (a *FileApi) UploadFiles(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	configUpload := global.Config.GetValueString("base", "source_path")

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<20)
	form, err := c.MultipartForm()
	if err != nil {
		apiReturn.ErrorByCode(c, 1300)
		return
	}
	defer form.RemoveAll()
	files := form.File["files[]"]
	errFiles := []string{}
	succMap := map[string]string{}
	// Same image-only whitelist as UploadImg: uploads are served back
	// from /uploads/, so arbitrary types (html/js/...) must not land there.
	agreeExts := []string{".png", ".jpg", ".gif", ".jpeg", ".webp", ".svg", ".ico"}
	for _, f := range files {
		fileExt := strings.ToLower(path.Ext(f.Filename))
		if f.Size > 20<<20 || !cmn.InArray(agreeExts, fileExt) {
			errFiles = append(errFiles, f.Filename)
			continue
		}
		fileName := cmn.Md5(fmt.Sprintf("%s%s", f.Filename, time.Now().String()))
		fildDir := fmt.Sprintf("%s/%d/%d/%d/", configUpload, time.Now().Year(), time.Now().Month(), time.Now().Day())
		if err := os.MkdirAll(fildDir, os.ModePerm); err != nil {
			errFiles = append(errFiles, f.Filename)
			continue
		}
		filepath := fmt.Sprintf("%s%s%s", fildDir, fileName, fileExt)
		if c.SaveUploadedFile(f, filepath) != nil {
			errFiles = append(errFiles, f.Filename)
		} else {
			// 成功
			// 像数据库添加记录
			mFile := models.File{}
			if _, err := mFile.AddFile(userInfo.ID, f.Filename, fileExt, filepath); err != nil {
				os.Remove(filepath)
				errFiles = append(errFiles, f.Filename)
				continue
			}
			succMap[f.Filename] = normalizeWebPath(filepath)
		}
	}

	apiReturn.SuccessData(c, gin.H{
		"succMap":  succMap,
		"errFiles": errFiles,
	})
}

func (a *FileApi) GetList(c *gin.Context) {
	list := []models.File{}
	userInfo, _ := base.GetCurrentUserInfo(c)
	if err := global.Db.Order("created_at desc").Find(&list, "user_id=?", userInfo.ID).Error; err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}

	data := []map[string]interface{}{}
	for _, v := range list {
		ext := strings.ToLower(v.Ext)
		if ext == "" {
			ext = strings.ToLower(path.Ext(v.Src))
		}
		var size int64
		for _, candidate := range []string{v.Src, strings.TrimPrefix(normalizeWebPath(v.Src), "/")} {
			if info, err := os.Stat(candidate); err == nil {
				size = info.Size()
				break
			}
		}
		data = append(data, map[string]interface{}{
			"src":        normalizeWebPath(v.Src),
			"fileName":   v.FileName,
			"id":         v.ID,
			"createTime": v.CreatedAt,
			"updateTime": v.UpdatedAt,
			"path":       v.Src,
			"ext":        ext,
			"size":       size,
			"kind":       fileKind(v.FileName, ext, size),
		})
	}
	apiReturn.SuccessListData(c, data, int64(len(list)))
}

// normalizeWebPath turns any historical stored form ("./uploads/...",
// "uploads/...", "/uploads/...") into a root-relative URL ("/uploads/...").
// The old code blindly cut the first character, which turned favicon
// records stored as "uploads/..." (filepath.Join drops the "./") into
// broken "ploads/..." URLs.
func normalizeWebPath(src string) string {
	clean := strings.ReplaceAll(strings.TrimSpace(src), "\\", "/")
	clean = strings.TrimPrefix(clean, "./")
	if !strings.HasPrefix(clean, "/") {
		clean = "/" + clean
	}
	return clean
}

// fileKind classifies a stored file as "icon" (site favicon / online icon
// cached by the panel) or "wallpaper" (image the user uploaded). Cached
// icons are recorded with the site host ("github.com"), "favicon" or
// "sucai999" as fileName, while uploads keep the original file name with
// an image extension.
func fileKind(fileName, ext string, size int64) string {
	name := strings.ToLower(strings.TrimSpace(fileName))
	if name == "favicon" || name == "sucai999" || ext == ".ico" {
		return "icon"
	}
	imageExts := []string{".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".bmp", ".avif"}
	hasImageExt := false
	for _, e := range imageExts {
		if strings.HasSuffix(name, e) {
			hasImageExt = true
			break
		}
	}
	if !hasImageExt {
		// Host-like name recorded by favicon caching.
		return "icon"
	}
	if ext == ".svg" && size > 0 && size < 256*1024 &&
		!strings.Contains(name, "wallpaper") && !strings.Contains(name, "background") {
		return "icon"
	}
	return "wallpaper"
}

func (a *FileApi) Deletes(c *gin.Context) {
	req := commonApiStructs.RequestDeleteIds[uint]{}
	userInfo, _ := base.GetCurrentUserInfo(c)
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	global.Db.Transaction(func(tx *gorm.DB) error {
		files := []models.File{}

		if err := tx.Order("created_at desc").Find(&files, "user_id=? AND id in ?", userInfo.ID, req.Ids).Error; err != nil {
			return err
		}

		for _, v := range files {
			os.Remove(v.Src)
		}

		if err := tx.Order("created_at desc").Delete(&files, "user_id=? AND id in ?", userInfo.ID, req.Ids).Error; err != nil {
			return err
		}

		return nil
	})

	apiReturn.Success(c)

}

// CleanupUnusedIcons is the unified unused-image cleanup used by the
// "图片清理" system app. It checks every place an uploaded image can be
// referenced (bookmarks, groups, avatars, wallpaper/panel/search/module
// config, system settings, notes and notices).
//
// An administrator cleans all accounts and also image files left in the
// uploads directory without a database record. A normal user only cleans
// image records belonging to their own account. With {"dryRun":true} it
// only reports what would be removed; otherwise one call removes all of it.
func (a *FileApi) CleanupUnusedIcons(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	isAdmin := userInfo.Role == 1
	var req struct {
		DryRun bool `json:"dryRun"`
	}
	_ = c.ShouldBindBodyWith(&req, binding.JSON)

	// Collect references. Empty userID means all accounts (admin only).
	var refs []string
	collect := func(query *gorm.DB, column string) {
		var values []string
		query.Pluck(column, &values)
		refs = append(refs, values...)
	}
	scope := func(db *gorm.DB) *gorm.DB {
		if isAdmin {
			return db
		}
		return db.Where("user_id=?", userInfo.ID)
	}
	collect(scope(global.Db.Model(&models.ItemIcon{})), "icon_json")
	collect(scope(global.Db.Model(&models.ItemIcon{})), "title")
	collect(scope(global.Db.Model(&models.ItemIcon{})), "url")
	collect(scope(global.Db.Model(&models.ItemIcon{})), "lan_url")
	collect(scope(global.Db.Model(&models.ItemIcon{})), "urls_json")
	collect(scope(global.Db.Model(&models.ItemIcon{})), "description")
	collect(scope(global.Db.Model(&models.ItemIconGroup{})), "icon")
	collect(scope(global.Db.Model(&models.ItemIconGroup{})), "title")
	collect(scope(global.Db.Model(&models.ItemIconGroup{})), "description")
	if isAdmin {
		collect(global.Db.Model(&models.User{}), "head_image")
	} else {
		collect(global.Db.Model(&models.User{}).Where("id=?", userInfo.ID), "head_image")
	}
	collect(scope(global.Db.Model(&models.UserConfig{})), "panel_json")
	collect(scope(global.Db.Model(&models.UserConfig{})), "search_engine_json")
	collect(scope(global.Db.Model(&models.ModuleConfig{})), "value_json")
	collect(global.Db.Model(&models.SystemSetting{}), "config_value")
	collect(scope(global.Db.Model(&models.Note{})), "title")
	collect(scope(global.Db.Model(&models.Note{})), "content")
	collect(scope(global.Db.Model(&models.Notice{})), "title")
	collect(scope(global.Db.Model(&models.Notice{})), "content")
	collect(scope(global.Db.Model(&models.Notice{})), "url")

	uploadRoot := filepath.Clean(global.Config.GetValueString("base", "source_path"))
	uploadRootAbs, _ := filepath.Abs(uploadRoot)
	physicalPath := func(src string) string {
		clean := filepath.Clean(strings.TrimSpace(src))
		if filepath.IsAbs(clean) {
			// Stored URLs look like /uploads/... while the directory on
			// disk is ./uploads/...; map the URL form back to disk.
			rel := strings.TrimPrefix(filepath.ToSlash(clean), "/")
			rootName := filepath.Base(uploadRootAbs)
			if rel == rootName || strings.HasPrefix(rel, rootName+"/") {
				return filepath.Join(uploadRootAbs, strings.TrimPrefix(rel, rootName))
			}
			return clean
		}
		abs, err := filepath.Abs(clean)
		if err == nil {
			return abs
		}
		return clean
	}
	insideUploads := func(abs string) bool {
		rel, err := filepath.Rel(uploadRootAbs, abs)
		return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
	}
	imageExts := map[string]bool{
		".png": true, ".jpg": true, ".jpeg": true, ".gif": true,
		".webp": true, ".svg": true, ".ico": true, ".bmp": true, ".avif": true,
	}

	type candidate struct {
		Path     string
		Src      string
		FileName string
		Size     int64
		IDs      []uint
		Orphan   bool
		Exists   bool
		Shared   bool // another account has a record for the same file
	}
	candidates := map[string]*candidate{}
	order := []string{}
	addCandidate := func(abs string) *candidate {
		if existing, ok := candidates[abs]; ok {
			return existing
		}
		rel, err := filepath.Rel(uploadRootAbs, abs)
		src := "/" + filepath.ToSlash(abs)
		if err == nil && !strings.HasPrefix(rel, "..") {
			src = "/" + filepath.Base(uploadRootAbs) + "/" + filepath.ToSlash(rel)
		}
		item := &candidate{Path: abs, Src: src, FileName: filepath.Base(abs)}
		if info, err := os.Stat(abs); err == nil && info.Mode().IsRegular() {
			item.Exists = true
			item.Size = info.Size()
		}
		candidates[abs] = item
		order = append(order, abs)
		return item
	}

	// All file records are needed to detect a file shared with another
	// account; only records in scope become cleanup candidates.
	allFiles := []models.File{}
	if err := global.Db.Find(&allFiles).Error; err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	for _, f := range allFiles {
		abs := physicalPath(f.Src)
		if !isAdmin && f.UserId != userInfo.ID {
			if item, ok := candidates[abs]; ok {
				item.Shared = true
			}
			continue
		}
		item := addCandidate(abs)
		item.IDs = append(item.IDs, f.ID)
		if f.FileName != "" && len(item.IDs) == 1 {
			item.FileName = f.FileName
		}
	}
	if !isAdmin {
		// A shared record may have been seen before the user's own record.
		for _, f := range allFiles {
			if f.UserId == userInfo.ID {
				continue
			}
			if item, ok := candidates[physicalPath(f.Src)]; ok {
				item.Shared = true
			}
		}
	}

	// Administrators also clean image files in uploads/ that have no
	// database record at all (leftovers from failed uploads or imports).
	if isAdmin {
		_ = filepath.WalkDir(uploadRootAbs, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				return nil
			}
			if !d.Type().IsRegular() || !imageExts[strings.ToLower(filepath.Ext(path))] {
				return nil
			}
			if _, ok := candidates[path]; !ok {
				addCandidate(path).Orphan = true
			}
			return nil
		})
	}

	// Match candidate names against all references in one pass.
	// Case-insensitive and URL-escape aware (ABC123.PNG, "my icon.png",
	// Chinese names): a referenced file must never be deleted.
	names := make([]string, 0, len(order)*2)
	for _, key := range order {
		item := candidates[key]
		names = append(names, filepath.Base(item.Path))
		if item.FileName != "" {
			names = append(names, item.FileName)
		}
	}
	referenced := referencedNames(names, refs)

	var unused []*candidate
	var totalSize int64
	usedCount := 0
	for _, key := range order {
		item := candidates[key]
		if referenced[filepath.Base(item.Path)] || referenced[item.FileName] {
			usedCount++
			continue
		}
		unused = append(unused, item)
		totalSize += item.Size
	}
	sort.Slice(unused, func(i, j int) bool {
		if unused[i].Size != unused[j].Size {
			return unused[i].Size > unused[j].Size
		}
		return unused[i].Path < unused[j].Path
	})

	deleted := 0
	var deletedSize int64
	failed := 0
	if !req.DryRun {
		for _, item := range unused {
			if item.Shared || !insideUploads(item.Path) {
				failed++
				continue
			}
			if item.Exists {
				if err := os.Remove(item.Path); err != nil && !os.IsNotExist(err) {
					failed++
					continue
				}
			}
			if len(item.IDs) > 0 {
				query := global.Db.Delete(&models.File{}, "id in ?", item.IDs)
				if query.Error != nil {
					failed++
					continue
				}
			}
			deleted++
			deletedSize += item.Size
		}
	}

	list := []map[string]interface{}{}
	for i, item := range unused {
		if i >= 200 {
			break
		}
		list = append(list, map[string]interface{}{
			"src":      item.Src,
			"fileName": item.FileName,
			"size":     item.Size,
			"orphan":   item.Orphan,
		})
	}

	apiReturn.SuccessData(c, gin.H{
		"dryRun":      req.DryRun,
		"allUsers":    isAdmin,
		"scanned":     len(order),
		"usedCount":   usedCount,
		"count":       len(unused),
		"totalSize":   totalSize,
		"deleted":     deleted,
		"deletedSize": deletedSize,
		"failed":      failed,
		"list":        list,
	})
}
