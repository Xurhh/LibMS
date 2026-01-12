package api

import (
	"Lib-system/config"
	"Lib-system/model"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetBooks(c *gin.Context) {
	db := config.GetDB()
	var books []model.Book

	// 分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset := (page - 1) * limit

	// 搜索参数
	searchTitle := c.Query("searchTitle")
	searchIsbn := c.Query("searchIsbn")
	// 构建动态查询
	query := db.Model(&model.Book{}).Preload("Publisher")

	if searchTitle != "" {
		query = query.Where("title LIKE ?", "%"+searchTitle+"%")
	}
	if searchIsbn != "" {
		query = query.Where("isbn = ?", "%"+searchIsbn+"%")
	}

	// 首先，在应用了搜索条件的基础上计算总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.Error("获取总数失败"))
		return
	}

	// 然后，在应用了搜索条件的基础上，添加分页来查询列表
	if err := query.Offset(offset).Limit(limit).Find(&books).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.Error("获取图书列表失败"))
		return
	}

	c.JSON(http.StatusOK, model.Success(gin.H{
		"total": total,
		"data":  books,
	}))
}

func GetBook(c *gin.Context) {
	db := config.GetDB()
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Error("error"+"无效的图书ID"))
		return
	}

	var book model.Book
	if err := db.Preload("Publisher").First(&book, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, model.Error("error"+"图书不存在"))
		} else {
			c.JSON(http.StatusInternalServerError, model.Error("error"+"获取图书失败"))
		}
		return
	}

	c.JSON(http.StatusOK, model.Success(book))
}

func AddBook(c *gin.Context) {
	db := config.GetDB()
	var book model.Book
	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(http.StatusBadRequest, model.Error("error "+err.Error()))
		return
	}
	book.AvailableQuantity = book.TotalQuantity

	if err := db.Create(&book).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.Error("error "+err.Error()))
		return
	}

	for i := 0; i < int(book.TotalQuantity); i++ {
		bookCopy := model.BookCopy{
			BookId:     book.BookId,
			Location:   "",
			BookStatus: model.BookWait,
			EntryDate:  time.Now(),
		}
		if err := db.Create(&bookCopy).Error; err != nil {
			c.JSON(http.StatusInternalServerError, model.Error("error 创建馆藏失败"))
			return
		}
	}

	c.JSON(http.StatusCreated, model.Success(book))

}

func UpdateBook(c *gin.Context) {
	db := config.GetDB()
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Error("error "+err.Error()))
		return
	}

	var book model.Book
	if err := db.First(&book, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, model.Error("error "+err.Error()))
		} else {
			c.JSON(http.StatusInternalServerError, model.Error("error "+err.Error()))
		}
		return
	}

	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(http.StatusBadRequest, model.Error("error "+err.Error()))
		return
	}

	if err := db.Save(&book).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.Error("error "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.Success(book))
}

func DeleteBook(c *gin.Context) {
	db := config.GetDB()
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Error("error "+err.Error()))
		return
	}

	if err := db.Delete(&model.Book{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.Error("error "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessNodata())
}
