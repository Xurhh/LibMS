package api

import (
	"Lib-system/config"
	"Lib-system/model"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func GetReaderList(c *gin.Context) {
	db := config.GetDB()
	var readers []model.Reader
	var total int64

	// 分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset := (page - 1) * limit

	// 搜索参数
	searchName := c.Query("name")
	searchId := c.Query("id")

	// 1. 构建基础查询，应用搜索条件
	tx := db.Model(&model.Reader{})
	if searchName != "" {
		tx = tx.Where("name LIKE ?", "%"+searchName+"%")
	}
	if searchId != "" {
		tx = tx.Where("reader_id = ?", searchId)
	}

	// 2. 在应用了搜索条件的基础上，执行 Count 获取总数
	if err := tx.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.Error("获取读者总数失败"))
		return
	}

	// 3. 在应用了搜索条件的基础上，继续添加 Preload 和分页，然后执行 Find
	if err := tx.Preload("ReaderCategory").Offset(offset).Limit(limit).Find(&readers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.Error("获取读者列表失败"))
		return
	}

	c.JSON(http.StatusOK, model.Success(gin.H{
		"total": total,
		"list":  readers,
	}))
}

func AddReader(c *gin.Context) {
	db := config.GetDB()
	var reader model.Reader
	if err := c.ShouldBindJSON(&reader); err != nil {
		c.JSON(http.StatusBadRequest, model.Error("无效的请求参数"))
		return
	}

	if reader.Gender == "" {
		reader.Gender = model.Unknown
	}

	reader.RegistrationDate = time.Now()

	if err := db.Create(&reader).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.Error("添加读者失败"))
		return
	}

	c.JSON(http.StatusOK, model.Success(reader))
}

func GetReaderDetail(c *gin.Context) {
	db := config.GetDB()
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Error("无效的ID"))
		return
	}

	var reader model.Reader
	if err := db.Preload("ReaderCategory").First(&reader, id).Error; err != nil {
		c.JSON(http.StatusNotFound, model.Error("读者不存在"))
		return
	}
	c.JSON(http.StatusOK, model.Success(reader))
}

func UpdateReader(c *gin.Context) {
	db := config.GetDB()
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Error("无效的ID"))
		return
	}

	var reader model.Reader
	if err := db.First(&reader, id).Error; err != nil {
		c.JSON(http.StatusNotFound, model.Error("读者不存在"))
		return
	}

	if err := c.ShouldBindJSON(&reader); err != nil {
		c.JSON(http.StatusBadRequest, model.Error("无效的请求参数"))
		return
	}

	if err := db.Save(&reader).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.Error("更新失败"))
		return
	}
	c.JSON(http.StatusOK, model.Success(reader))
}

func DeleteReader(c *gin.Context) {
	db := config.GetDB()
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Error("无效的ID"))
		return
	}

	if err := db.Delete(&model.Reader{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.Error("删除失败"))
		return
	}
	c.JSON(http.StatusOK, model.Success("删除成功"))
}

func GetReaderCategoryList(c *gin.Context) {
	db := config.GetDB()
	var categories []model.ReaderCategory
	if err := db.Find(&categories).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.Error("获取列表失败"))
		return
	}
	c.JSON(http.StatusOK, model.Success(categories))
}
