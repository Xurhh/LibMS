package router

import (
	"Lib-system/api"
	"Lib-system/util" // 引入JWT工具包

	"github.com/gin-gonic/gin"
)

func SetupRouter(r *gin.Engine) {
	apiGroup := r.Group("/api")
	{
		// 认证相关路由，不需要登录
		auth := apiGroup.Group("/auth")
		{
			auth.POST("/login", api.Login)
		}

		// 创建一个需要认证的路由组
		authedGroup := apiGroup.Group("")
		authedGroup.Use(util.AuthMiddleware()) // 应用JWT认证中间件
		{
			// 登出
			authedGroup.POST("/auth/logout", api.Logout)

			// 读者管理
			readerGroup := authedGroup.Group("/readers")
			{
				readerGroup.GET("", api.GetReaderList)
				readerGroup.POST("", api.AddReader)
				readerGroup.GET("/:id", api.GetReaderDetail)
				readerGroup.PUT("/:id", api.UpdateReader)
				readerGroup.DELETE("/:id", api.DeleteReader)

			}

			// 读者类别管理
			authedGroup.GET("/reader-types", api.GetReaderCategoryList)

			// 出版社管理
			publisherGroup := authedGroup.Group("/publishers")
			{
				publisherGroup.GET("", api.GetPublisherList)
				publisherGroup.GET("/:id", api.GetPublisher)
				publisherGroup.POST("", api.AddPublisher)
				publisherGroup.PUT("/:id", api.UpdatePublisher)
				publisherGroup.DELETE("/:id", api.DeletePublisher)
			}

			bookGroup := authedGroup.Group("/books")
			{
				bookGroup.GET("", api.GetBooks)
				bookGroup.GET("/:id", api.GetBook)
				bookGroup.POST("", api.AddBook)
				bookGroup.PUT("/:id", api.UpdateBook)
				bookGroup.DELETE("/:id", api.DeleteBook)
			}

			inventoryGroup := authedGroup.Group("/inventory")
			{
				inventoryGroup.GET("", api.GetInventory)
				inventoryGroup.GET("/:id", api.GetInventoryDetail)
				inventoryGroup.POST("", api.AddInventory)
				inventoryGroup.PUT("/:id", api.UpdateInventory)
				inventoryGroup.DELETE("/:id", api.DeleteInventory)
			}

			borrowGroup := authedGroup.Group("/borrows")
			{
				borrowGroup.GET("", api.GetBorrows)
				borrowGroup.POST("", api.AddBorrow)
				borrowGroup.DELETE("/:id", api.DeleteBorrow)
			}

			returnGroup := authedGroup.Group("/returns")
			{
				returnGroup.GET("", api.GetReturns)
				returnGroup.POST("", api.AddReturn)
			}

			fineGroup := authedGroup.Group("/fines")
			{
				fineGroup.GET("", api.GetFines)
				fineGroup.POST("/:fineId/pay", api.PayFine)
			}
			// ... 其他需要认证的路由
		}
	}
}
