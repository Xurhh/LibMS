package api

import (
	"Lib-system/config"
	"Lib-system/model"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func GetInventory(c *gin.Context) {
	db := config.GetDB()
	var bookCopies []model.BookCopy

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset := (page - 1) * limit

	status := c.Query("status")
	fmt.Print(status)
	title := c.Query("title")

	query := db.Model(&model.BookCopy{}).Joins("JOIN books ON book_copies.book_id = books.book_id").Preload("Book")

	if status != "" {
		status = strings.Trim(status, "\"")
		query = query.Where("book_copies.book_status = ?", status)
	}
	if title != "" {
		query = query.Where("books.title LIKE ?", "%"+title+"%")
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.Error("获取总数失败"))
		return
	}

	if err := query.Offset(offset).Limit(limit).Find(&bookCopies).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.Error("获取馆藏列表失败"))
		return
	}

	c.JSON(http.StatusOK, model.Success(gin.H{
		"total": total,
		"data":  bookCopies,
	}))
}

// GetInventoryDetail 获取单个馆藏详情
func GetInventoryDetail(c *gin.Context) {
	db := config.GetDB()
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Error("无效的馆藏ID"))
		return
	}

	var bookCopy model.BookCopy
	if err := db.Preload("Book").First(&bookCopy, id).Error; err != nil {
		if err.Error() == "record not found" {
			c.JSON(http.StatusNotFound, model.Error("馆藏不存在"))
		} else {
			c.JSON(http.StatusInternalServerError, model.Error("获取馆藏失败"))
		}
		return
	}

	c.JSON(http.StatusOK, model.Success(bookCopy))
}

// AddInventory 添加馆藏
func AddInventory(c *gin.Context) {
	db := config.GetDB()
	var bookCopy model.BookCopy
	if err := c.ShouldBindJSON(&bookCopy); err != nil {
		c.JSON(http.StatusBadRequest, model.Error("无效的请求数据"))
		return
	}

	bookCopy.EntryDate = time.Now()
	if err := db.Create(&bookCopy).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.Error("添加馆藏失败"))
		return
	}

	c.JSON(http.StatusCreated, model.Success(bookCopy))
}

// UpdateInventory 更新馆藏
func UpdateInventory(c *gin.Context) {
	db := config.GetDB()
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Error("无效的馆藏ID"))
		return
	}

	var bookCopy model.BookCopy
	if err := db.First(&bookCopy, id).Error; err != nil {
		if err.Error() == "record not found" {
			c.JSON(http.StatusNotFound, model.Error("馆藏不存在"))
		} else {
			c.JSON(http.StatusInternalServerError, model.Error("查找馆藏失败"))
		}
		return
	}

	if err := c.ShouldBindJSON(&bookCopy); err != nil {
		c.JSON(http.StatusBadRequest, model.Error("无效的请求数据"))
		return
	}

	if err := db.Save(&bookCopy).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.Error("更新馆藏失败"))
		return
	}

	c.JSON(http.StatusOK, model.Success(bookCopy))
}

func DeleteInventory(c *gin.Context) {
	db := config.GetDB()
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Error("无效的馆藏ID"))
		return
	}

	if err := db.Delete(&model.BookCopy{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.Error("删除馆藏失败"))
		return
	}

	c.JSON(http.StatusOK, model.Success(gin.H{"message": "馆藏删除成功"}))
}
