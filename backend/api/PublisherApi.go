package api

import (
	"Lib-system/config"
	"Lib-system/model"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetPublisherList(c *gin.Context) {
	db := config.GetDB()
	var publisherList []model.Publisher

	// 分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset := (page - 1) * limit

	// 搜索参数
	searchName := c.Query("name")

	// 构建动态查询
	query := db.Model(&model.Publisher{})

	if searchName != "" {
		query = query.Where("publisher_name LIKE ?", "%"+searchName+"%")
	}

	// 首先，在应用了搜索条件的基础上计算总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.Error("获取总数失败"))
		return
	}

	// 然后，在应用了搜索条件的基础上，添加分页来查询列表
	if err := query.Offset(offset).Limit(limit).Find(&publisherList).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.Error("获取出版社列表失败"))
		return
	}

	c.JSON(http.StatusOK, model.Success(gin.H{
		"total": total,
		"data":  publisherList,
	}))
}

func GetPublisher(c *gin.Context) {
	db := config.GetDB()
	var Publisher model.Publisher
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Error("无效的ID"))
		return
	}
	db.First(&Publisher, id)

	c.JSON(http.StatusOK, model.Success(Publisher))

}

func AddPublisher(c *gin.Context) {
	db := config.GetDB()
	var publisher model.Publisher
	if err := c.ShouldBind(&publisher); err != nil {
		c.JSON(http.StatusBadRequest, model.Error(err.Error()))
		return
	}

	if err := db.Create(&publisher).Error; err != nil {
		c.JSON(400, model.Error("error"+err.Error()))
	}
	c.JSON(200, model.Success(publisher))
}

func UpdatePublisher(c *gin.Context) {
	db := config.GetDB()
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, model.Error("error"+err.Error()))
	}
	var publisher model.Publisher

	if err := db.First(&publisher, id).Error; err != nil {
		c.JSON(400, model.Error("can't find publisher"+err.Error()))
		return
	}
	if err := c.ShouldBind(&publisher); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error on binding json": err.Error()})
	}

	if err := db.Save(&publisher).Error; err != nil {
		c.JSON(400, model.Error("can't update "+err.Error()))
	}

	c.JSON(200, model.Success(publisher))
}

func DeletePublisher(c *gin.Context) {
	db := config.GetDB()
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, model.Error("can't find id "+err.Error()))

	}

	if err := db.Delete(&model.Publisher{}, id).Error; err != nil {
		c.JSON(400, model.Error("can't delete "+err.Error()))
		return
	}
	c.JSON(200, model.Success("delete success"))

}
