package httpserv

import (
	"LibraryManagementSystem/core/conf"
	"LibraryManagementSystem/core/log"
	"LibraryManagementSystem/core/middleware"

	"github.com/ZSLTChenXiYin/MyGO/httpserv"
)

var (
	engine *httpserv.Engine
)

func Init() error {
	engine = httpserv.NewEngine(conf.Conf())

	err := engine.Init(log.StdLogger(), log.ZapLogger(), "", "")
	if err != nil {
		return err
	}

	api_group := engine.Engine().Group("/api")
	{
		api_group.GET("/health", getApiHealthController)

		captcha_group := api_group.Group("/captcha")
		{
			captcha_group.POST("/email", postApiCaptchaEmailController)
		}

		user_group := api_group.Group("/user")
		{
			user_group.POST("/register", postApiUserRegisterController) // 注册
			user_group.POST("/login", postApiUserLoginController)       // 登录

			user_group.Use(middleware.Auth())
			{
				user_group.POST("/refresh", postApiUserRefreshController) // 刷新令牌
				user_group.POST("/logout", postApiUserLogoutController)   // 登出

				user_group.GET("/info", getApiUserInfoController)           // 获取用户信息
				user_group.PUT("/update", putApiUserUpdateController)       // 修改用户信息
				user_group.PUT("/password", putApiUserPasswordController)   // 修改用户密码
				user_group.DELETE("/delete", deleteApiUserDeleteController) // 删除用户
			}
		}

		book_group := api_group.Group("/book")
		book_group.Use(middleware.Auth())
		{
			book_group.POST("/borrow", postApiBookBorrowController) // 借书
			book_group.PUT("/renew", putApiBookRenewController)     // 续借
			book_group.PUT("/return", putApiBookReturnController)   // 还书
			book_group.GET("/history", getApiBookHistoryController) // 借阅历史
		}

		statistics_group := api_group.Group("/statistics")
		{
			// 热门图书借阅排行榜
			statistics_group.GET("/hot", getApiStatisticsHotController)
		}
	}

	admin_group := engine.Engine().Group("/admin")
	admin_group.Use(middleware.Auth())
	{
		admin_group.GET("/health", getAdminHealthController)

		book_group := admin_group.Group("/book")
		{
			book_group.POST("/add", postAdminBookAddController)
			book_group.GET("/list", getAdminBookListController)
			book_group.GET("/info", getAdminBookInfoController)
			book_group.PUT("/update", putAdminBookUpdateController)
			book_group.DELETE("/delete", deleteAdminBookDeleteController)
		}
	}

	return nil
}

func Engine() *httpserv.Engine {
	return engine
}
