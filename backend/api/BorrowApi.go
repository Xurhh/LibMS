package api

import (
	"Lib-system/config"
	"Lib-system/model"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetBorrows(c *gin.Context) {
	db := config.GetDB()

	var borrowRecords []model.BorrowRecord

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset := (page - 1) * limit

	status := c.Query("status")
	status = strings.Trim(status, "\"")
	readerName := c.Query("readerName")

	// 基础查询，用于过滤和计数
	query := db.Model(&model.BorrowRecord{})

	if status != "" {
		query = query.Where("borrow_status = ?", status)
	}
	if readerName != "" {
		// 使用 Joins 进行过滤
		query = query.Joins("JOIN readers ON borrow_records.reader_id = readers.reader_id").
			Where("readers.name LIKE ?", "%"+readerName+"%")
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.Error("获取总数失败"))
		return
	}

	// 使用 Preload 获取完整的关联数据
	// 不再使用 Joins，避免数据映射混乱
	fullQuery := db.Model(&model.BorrowRecord{}).Preload("Reader").Preload("BookCopy.Book")

	if status != "" {
		fullQuery = fullQuery.Where("borrow_status = ?", status)
	}
	if readerName != "" {
		// 使用子查询来应用 readerName 的过滤条件
		subQuery := db.Model(&model.Reader{}).Select("reader_id").Where("name LIKE ?", "%"+readerName+"%")
		fullQuery = fullQuery.Where("reader_id IN (?)", subQuery)
	}

	if err := fullQuery.Offset(offset).Limit(limit).Order("record_id desc").Find(&borrowRecords).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.Error("获取借阅记录失败"))
		return
	}

	c.JSON(http.StatusOK, model.Success(gin.H{
		"total": total,
		"data":  borrowRecords,
	}))
}

// AddBorrow 新建借阅
func AddBorrow(c *gin.Context) {
	db := config.GetDB()
	var borrowRecord model.BorrowRecord
	if err := c.ShouldBindJSON(&borrowRecord); err != nil {
		c.JSON(http.StatusBadRequest, model.Error("无效的请求数据"))
		return
	}

	// 使用事务
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 检查书籍副本是否可借
	var copy model.BookCopy
	if err := tx.First(&copy, borrowRecord.CopyId).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusNotFound, model.Error("书籍副本不存在"))
		return
	}
	if copy.BookStatus != model.BookWait {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, model.Error("该书 籍已被借出或不存在"))
		return
	}

	// 检查读者是否超过最大借阅数量
	var reader model.Reader
	if err := tx.Preload("ReaderCategory").First(&reader, borrowRecord.ReaderId).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusNotFound, model.Error("读者不存在"))
		return
	}
	var count int64
	tx.Model(&model.BorrowRecord{}).Where("reader_id = ? AND borrow_status = ?", reader.ReaderId, model.OnBorrow).Count(&count)
	if count >= int64(reader.ReaderCategory.MaxBorrowLimit) {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, model.Error("已达到最大借阅数量"))
		return
	}

	borrowRecord.BorrowStatus = model.OnBorrow
	borrowRecord.BorrowData = time.Now()
	borrowRecord.DueDate = time.Now().AddDate(0, 0, reader.ReaderCategory.MaxBorrowLimit)

	newBorrow := map[string]interface{}{
		"reader_id":     borrowRecord.ReaderId,
		"copy_id":       borrowRecord.CopyId,
		"borrow_data":   borrowRecord.BorrowData,
		"due_date":      borrowRecord.DueDate,
		"borrow_status": borrowRecord.BorrowStatus,
	}

	if err := tx.Model(&model.BorrowRecord{}).Create(&newBorrow).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, model.Error("新建借阅失败: "+err.Error()))
		return
	}

	// 更新馆藏状态为已借出
	if err := tx.Model(&model.BookCopy{}).Where("copy_id = ?", borrowRecord.CopyId).Update("book_status", model.BookBorrowed).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, model.Error("更新馆藏状态失败"))
		return
	}

	// 减少书籍可用数量
	if err := tx.Model(&model.Book{}).Where("book_id = (SELECT book_id FROM book_copies WHERE copy_id = ?)", borrowRecord.CopyId).Update("available_quantity", gorm.Expr("available_quantity - 1")).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, model.Error("更新可用数量失败"))
		return
	}

	tx.Commit()
	c.JSON(http.StatusCreated, model.Success(newBorrow))
}

// DeleteBorrow 取消借阅
func DeleteBorrow(c *gin.Context) {
	db := config.GetDB()
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Error("无效的借阅ID"))
		return
	}

	var borrowRecord model.BorrowRecord
	if err := db.First(&borrowRecord, id).Error; err != nil {
		if err.Error() == "record not found" {
			c.JSON(http.StatusNotFound, model.Error("借阅记录不存在"))
		} else {
			c.JSON(http.StatusInternalServerError, model.Error("查找借阅记录失败"))
		}
		return
	}

	if borrowRecord.BorrowStatus != model.OnBorrow {
		c.JSON(http.StatusBadRequest, model.Error("只能取消正在借阅的记录"))
		return
	}

	if err := db.Delete(&borrowRecord).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.Error("取消借阅失败"))
		return
	}

	// 更新馆藏状态为在馆可借
	if err := db.Model(&model.BookCopy{}).Where("copy_id = ?", borrowRecord.CopyId).Update("book_status", model.BookWait).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.Error("更新馆藏状态失败"))
		return
	}

	c.JSON(http.StatusOK, model.Success(gin.H{"message": "借阅取消成功"}))
}
