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

func GetReturns(c *gin.Context) {
	db := config.GetDB()
	var borrowRecords []model.BorrowRecord

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset := (page - 1) * limit

	readerName := c.Query("readerName")

	query := db.Model(&model.BorrowRecord{}).Where("borrow_status IN (?)", []model.BorrowStatus{model.Return, model.DelayReturn, model.Lost}).Joins("JOIN readers ON borrow_records.reader_id = readers.reader_id").Preload("Reader").Preload("BookCopy.Book")

	if readerName != "" {
		query = query.Where("readers.name LIKE ?", "%"+readerName+"%")
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.Error("获取总数失败"))
		return
	}

	if err := query.Offset(offset).Limit(limit).Find(&borrowRecords).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.Error("获取归还记录失败"))
		return
	}

	c.JSON(http.StatusOK, model.Success(gin.H{
		"total": total,
		"data":  borrowRecords,
	}))
}

// AddReturn 办理归还
func AddReturn(c *gin.Context) {
	additionFine := 0.0
	db := config.GetDB()
	var returnData struct {
		RecordId          uint   `json:"RecordId"`
		ReturnDate        string `json:"ReturnDate"`
		Condition         string `json:"Condition"`
		DamageDescription string `json:"DamageDescription"`
	}
	if err := c.ShouldBindJSON(&returnData); err != nil {
		c.JSON(http.StatusBadRequest, model.Error("无效的请求数据"))
		return
	}

	var borrowRecord model.BorrowRecord
	if err := db.First(&borrowRecord, returnData.RecordId).Error; err != nil {
		if err.Error() == "record not found" {
			c.JSON(http.StatusNotFound, model.Error("借阅记录不存在"))
		} else {
			c.JSON(http.StatusInternalServerError, model.Error("查找借阅记录失败"))
		}
		return
	}

	if borrowRecord.BorrowStatus != model.OnBorrow {
		c.JSON(http.StatusBadRequest, model.Error("记录已归还"))
		return
	}

	returnTime, err := time.Parse(time.RFC3339, returnData.ReturnDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Error("无效的归还日期"))
		return
	}

	borrowRecord.ReturnDate = returnTime
	if returnTime.After(borrowRecord.DueDate) {
		borrowRecord.BorrowStatus = model.DelayReturn
	} else {
		borrowRecord.BorrowStatus = model.Return
	}

	if err := db.Save(&borrowRecord).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.Error("更新借阅记录失败"))
		return
	}

	// 更新馆藏状态
	db.Preload("Reader").Preload("BookCopy").First(&borrowRecord)

	if returnData.Condition == "good" {
		db.Model(&model.Book{}).Where("book_id = ? ", borrowRecord.BookCopy.BookId).Update("available_quantity", gorm.Expr("available_quantity + 1"))
		db.Model(&model.BookCopy{}).Where("copy_id = ?", borrowRecord.CopyId).Update("book_status", model.BookWait)

	} else {
		db.Model(&model.BookCopy{}).Where("copy_id = ?", borrowRecord.CopyId).Update("book_status", model.BookFixing)
		additionFine += 10.0
	}

	// 检查是否逾期并创建罚款记录
	if borrowRecord.ReturnDate.After(borrowRecord.DueDate) || additionFine != 0.0 {

		daysLate := int(borrowRecord.ReturnDate.Sub(borrowRecord.DueDate).Hours() / 24)
		fineAmount := 0.0
		var reason string
		if daysLate <= 0 {
			fineAmount = additionFine
			reason = "损坏"

		} else if daysLate > 1 {
			fineAmount = float64(daysLate) * 1.0 // 每日罚款1元，可调整
			fineAmount += additionFine
			reason = "逾期"
		} else {
			fineAmount = float64(daysLate) * 1.0 // 每日罚款1元，可调整
			fineAmount += additionFine
			reason = "逾期且损坏"
		}

		// 使用 map 创建罚款记录，避免插入空的 payment_date
		fine := map[string]interface{}{
			"reader_id":  borrowRecord.ReaderId,
			"record_id":  borrowRecord.RecordId,
			"amount":     fineAmount,
			"reason":     reason,
			"issue_date": time.Now(),
			"status":     model.Unpay,
		}
		if err := db.Model(&model.Fine{}).Create(&fine).Error; err != nil {
			c.JSON(http.StatusInternalServerError, model.Error("创建罚款记录失败: "+err.Error()))
			return
		}
	}

	c.JSON(http.StatusOK, model.Success(borrowRecord))
}
