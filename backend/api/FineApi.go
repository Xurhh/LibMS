package api

import (
	"Lib-system/config"
	"Lib-system/model"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func GetFines(c *gin.Context) {
	db := config.GetDB()
	var fines []model.Fine

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset := (page - 1) * limit

	readerName := c.Query("readerName")
	fineStatus := c.Query("fineStatus")
	if fineStatus != "" {
		if fineStatus == "unpaid" {
			fineStatus = "未缴费"
		} else if fineStatus == "paid" {
			fineStatus = "已缴费"
		} else {
			c.JSON(400, model.Error("未知状态"))
		}
	}

	query := db.Model(&model.Fine{}).Joins("JOIN readers ON fines.reader_id = readers.reader_id").Preload("Reader").
		Preload("BorrowRecord")

	if readerName != "" {
		query = query.Where("readers.name LIKE ?", "%"+readerName+"%")
	}
	if fineStatus != "" {
		query = query.Where("fines.status = ?", fineStatus)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.Error("获取总数失败"))
		return
	}

	if err := query.Offset(offset).Limit(limit).Find(&fines).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.Error("获取罚款记录失败"))
		return
	}

	c.JSON(http.StatusOK, model.Success(gin.H{
		"total": total,
		"data":  fines,
	}))
}

func PayFine(c *gin.Context) {
	db := config.GetDB()
	fineIdStr := c.Param("fineId")
	fineId, err := strconv.Atoi(fineIdStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Error("无效的罚款ID"))
		return
	}

	var payData struct {
		PaymentAmount float64 `json:"paymentAmount"`
		PaymentMethod string  `json:"paymentMethod"`
		Remark        string  `json:"remark"`
	}
	if err := c.ShouldBindJSON(&payData); err != nil {
		c.JSON(http.StatusBadRequest, model.Error("无效的请求数据"))
		return
	}

	var fine model.Fine
	if err := db.First(&fine, fineId).Error; err != nil {
		if err.Error() == "record not found" {
			c.JSON(http.StatusNotFound, model.Error("罚款记录不存在"))
		} else {
			c.JSON(http.StatusInternalServerError, model.Error("查找罚款记录失败"))
		}
		return
	}

	if fine.Status == model.Payed {
		c.JSON(http.StatusBadRequest, model.Error("罚款已缴费"))
		return
	}

	fine.PaymentDate = time.Now()
	fine.Status = model.Payed

	if err := db.Save(&fine).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.Error("更新罚款失败"))
		return
	}

	c.JSON(http.StatusOK, model.Success(fine))
}
