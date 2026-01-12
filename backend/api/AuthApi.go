package api

import (
	"Lib-system/config"
	"Lib-system/model"
	"Lib-system/util"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Auth struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func Login(c *gin.Context) {
	var auth Auth

	if err := c.ShouldBindJSON(&auth); err != nil {
		c.JSON(http.StatusBadRequest, model.Error("请求参数无效"))
		return
	}

	db := config.GetDB()
	var staff model.Staff

	result := db.Where("username = ?", auth.Username).First(&staff)

	if result.Error != nil {

		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusBadRequest, model.Error("用户名不存在"))
		} else {
			// 如果是其他数据库错误
			c.JSON(http.StatusInternalServerError, model.Error(result.Error.Error()))
		}
		return
	}

	if staff.Password == auth.Password {

		token, err := util.GenerateToken(staff.StaffId, staff.Username)
		if err != nil {
			c.JSON(http.StatusInternalServerError, model.Error("token error"))
		}
		c.JSON(http.StatusOK, model.Success(gin.H{
			"token": token, // 占位符
			"user":  staff,
		}))
	} else {

		c.JSON(http.StatusBadRequest, model.Error("用户名或密码错误"))
	}
}

func Logout(c *gin.Context) {

	c.JSON(http.StatusOK, model.Success("登出成功"))
}
