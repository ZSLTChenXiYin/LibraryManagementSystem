package httpserv

import (
	"fmt"
	"net/http"

	"LibraryManagementSystem/core/log"
	"LibraryManagementSystem/core/validate"
	"LibraryManagementSystem/pkg/errors"

	"github.com/gin-gonic/gin"
)

const (
	ErrorStringControllerRequestBindFailed     = "请求参数解析失败"
	ErrorStringControllerRequestValidateFailed = "请求参数验证失败"
	ErrorStringControllerServiceFailed         = "%s服务调用失败"
)

func getApiHealthController(c *gin.Context) {
	c.JSON(http.StatusOK, nil)
}

func postApiCaptchaEmailController(c *gin.Context) {
	req := &postApiCaptchaEmailRequest{}
	if err := c.ShouldBindJSON(req); err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrorStringControllerRequestBindFailed})
		return
	}

	if err := validate.Validate(req); err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrorStringControllerRequestValidateFailed})
		return
	}

	err := postApiCaptchaEmailService(req)
	if err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf(ErrorStringControllerServiceFailed, "邮箱验证")})
		return
	}

	c.JSON(http.StatusOK, nil)
}

func postApiUserRegisterController(c *gin.Context) {
	req := &postApiUserRegisterRequest{}
	if err := c.ShouldBindJSON(req); err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrorStringControllerRequestBindFailed})
		return
	}

	if err := validate.Validate(req); err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrorStringControllerRequestValidateFailed})
		return
	}

	err := postApiUserRegisterService(req)
	if err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf(ErrorStringControllerServiceFailed, "用户注册")})
		return
	}

	c.JSON(http.StatusOK, nil)
}

func postApiUserLoginController(c *gin.Context) {
	req := &postApiUserLoginRequest{}
	if err := c.ShouldBindJSON(req); err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrorStringControllerRequestBindFailed})
		return
	}

	if err := validate.Validate(req); err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrorStringControllerRequestValidateFailed})
		return
	}

	resp, err := postApiUserLoginService(req, c.ClientIP())
	if err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf(ErrorStringControllerServiceFailed, "用户登录")})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func postApiUserRefreshController(c *gin.Context) {
	vtoken, exists := c.Get("token")
	if !exists {
		c.Error(errors.NewNonStandardError(fmt.Errorf("token不存在")))
		c.JSON(http.StatusBadRequest, gin.H{"error": "token不存在"})
		return
	}
	token := vtoken.(string)

	resp, err := postApiUserRefreshService(token, c.ClientIP())
	if err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf(ErrorStringControllerServiceFailed, "用户刷新")})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func postApiUserLogoutController(c *gin.Context) {
	vtoken, exists := c.Get("token")
	if !exists {
		c.Error(errors.NewNonStandardError(fmt.Errorf("token不存在")))
		c.JSON(http.StatusBadRequest, gin.H{"error": "token不存在"})
		return
	}
	token := vtoken.(string)

	err := postApiUserLogoutService(token, c.ClientIP())
	if err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf(ErrorStringControllerServiceFailed, "用户登出")})
		return
	}

	c.JSON(http.StatusOK, nil)
}

func getApiUserInfoController(c *gin.Context) {
	vtoken, exists := c.Get("token")
	if !exists {
		c.Error(errors.NewNonStandardError(fmt.Errorf("token不存在")))
		c.JSON(http.StatusBadRequest, gin.H{"error": "token不存在"})
		return
	}
	token := vtoken.(string)

	log.StdLogger().Debugf("token: %v", token)

	resp, err := getApiUserInfoService(token, c.ClientIP())
	if err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf(ErrorStringControllerServiceFailed, "用户信息")})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func putApiUserUpdateController(c *gin.Context) {
	vtoken, exists := c.Get("token")
	if !exists {
		c.Error(errors.NewNonStandardError(fmt.Errorf("token不存在")))
		c.JSON(http.StatusBadRequest, gin.H{"error": "token不存在"})
		return
	}
	token := vtoken.(string)

	req := &putApiUserUpdateRequest{}
	if err := c.ShouldBindJSON(req); err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrorStringControllerRequestBindFailed})
		return
	}

	if err := validate.Validate(req); err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrorStringControllerRequestValidateFailed})
		return
	}

	err := putApiUserUpdateService(req, token, c.ClientIP())
	if err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf(ErrorStringControllerServiceFailed, "用户更新")})
		return
	}

	c.JSON(http.StatusOK, nil)
}

func putApiUserPasswordController(c *gin.Context) {
	vtoken, exists := c.Get("token")
	if !exists {
		c.Error(errors.NewNonStandardError(fmt.Errorf("token不存在")))
		c.JSON(http.StatusBadRequest, gin.H{"error": "token不存在"})
		return
	}
	token := vtoken.(string)

	req := &putApiUserPasswordRequest{}
	if err := c.ShouldBindJSON(req); err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrorStringControllerRequestBindFailed})
		return
	}

	if err := validate.Validate(req); err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrorStringControllerRequestValidateFailed})
		return
	}

	err := putApiUserPasswordService(req, token, c.ClientIP())
	if err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf(ErrorStringControllerServiceFailed, "用户密码更新")})
		return
	}

	c.JSON(http.StatusOK, nil)
}

func deleteApiUserDeleteController(c *gin.Context) {
	vtoken, exists := c.Get("token")
	if !exists {
		c.Error(errors.NewNonStandardError(fmt.Errorf("token不存在")))
		c.JSON(http.StatusBadRequest, gin.H{"error": "token不存在"})
		return
	}
	token := vtoken.(string)

	err := deleteApiUserDeleteService(token, c.ClientIP())
	if err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf(ErrorStringControllerServiceFailed, "用户删除")})
		return
	}

	c.JSON(http.StatusOK, nil)
}

func postApiBookBorrowController(c *gin.Context) {
	vtoken, exists := c.Get("token")
	if !exists {
		c.Error(errors.NewNonStandardError(fmt.Errorf("token不存在")))
		c.JSON(http.StatusBadRequest, gin.H{"error": "token不存在"})
		return
	}
	token := vtoken.(string)

	req := &postApiBookBorrowRequest{}
	if err := c.ShouldBindJSON(req); err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrorStringControllerRequestBindFailed})
		return
	}

	if err := validate.Validate(req); err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrorStringControllerRequestValidateFailed})
		return
	}

	err := postApiBookBorrowService(req, token, c.ClientIP())
	if err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf(ErrorStringControllerServiceFailed, "借阅图书")})
		return
	}

	c.JSON(http.StatusOK, nil)
}

func putApiBookRenewController(c *gin.Context) {
	vtoken, exists := c.Get("token")
	if !exists {
		c.Error(errors.NewNonStandardError(fmt.Errorf("token不存在")))
		c.JSON(http.StatusBadRequest, gin.H{"error": "token不存在"})
		return
	}
	token := vtoken.(string)

	req := &putApiBookRenewRequest{}
	if err := c.ShouldBindJSON(req); err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrorStringControllerRequestBindFailed})
		return
	}

	if err := validate.Validate(req); err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrorStringControllerRequestValidateFailed})
		return
	}

	err := putApiBookRenewService(req, token, c.ClientIP())
	if err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf(ErrorStringControllerServiceFailed, "续借图书")})
		return
	}

	c.JSON(http.StatusOK, nil)
}

func putApiBookReturnController(c *gin.Context) {
	vtoken, exists := c.Get("token")
	if !exists {
		c.Error(errors.NewNonStandardError(fmt.Errorf("token不存在")))
		c.JSON(http.StatusBadRequest, gin.H{"error": "token不存在"})
		return
	}
	token := vtoken.(string)

	req := &putApiBookReturnRequest{}
	if err := c.ShouldBindJSON(req); err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrorStringControllerRequestBindFailed})
		return
	}

	if err := validate.Validate(req); err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrorStringControllerRequestValidateFailed})
		return
	}

	err := putApiBookReturnService(req, token, c.ClientIP())
	if err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf(ErrorStringControllerServiceFailed, "还书图书")})
		return
	}

	c.JSON(http.StatusOK, nil)
}

func getApiBookHistoryController(c *gin.Context) {
	vtoken, exists := c.Get("token")
	if !exists {
		c.Error(errors.NewNonStandardError(fmt.Errorf("token不存在")))
		c.JSON(http.StatusBadRequest, gin.H{"error": "token不存在"})
		return
	}
	token := vtoken.(string)

	resp, err := getApiBookHistoryService(token, c.ClientIP())
	if err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf(ErrorStringControllerServiceFailed, "图书借阅历史")})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func getApiStatisticsHotController(c *gin.Context) {
	resp, err := getApiStatisticsHotService()
	if err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf(ErrorStringControllerServiceFailed, "图书借阅历史")})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func getAdminHealthController(c *gin.Context) {
	vtoken, exists := c.Get("token")
	if !exists {
		c.Error(errors.NewNonStandardError(fmt.Errorf("token不存在")))
		c.JSON(http.StatusBadRequest, gin.H{"error": "token不存在"})
		return
	}
	token := vtoken.(string)

	err := getApiHealthService(token, c.ClientIP())
	if err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf(ErrorStringControllerServiceFailed, "健康检查")})
		return
	}

	c.JSON(http.StatusOK, nil)
}

func postAdminBookAddController(c *gin.Context) {
	vtoken, exists := c.Get("token")
	if !exists {
		c.Error(errors.NewNonStandardError(fmt.Errorf("token不存在")))
		c.JSON(http.StatusBadRequest, gin.H{"error": "token不存在"})
		return
	}
	token := vtoken.(string)

	req := &postAdminBookAddRequest{}
	if err := c.ShouldBindJSON(req); err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrorStringControllerRequestBindFailed})
		return
	}

	if err := validate.Validate(req); err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrorStringControllerRequestValidateFailed})
		return
	}

	err := postAdminBookAddService(req, token, c.ClientIP())
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf(ErrorStringControllerServiceFailed, "添加图书")})
		return
	}

	c.JSON(http.StatusOK, nil)
}

func getAdminBookListController(c *gin.Context) {
	vtoken, exists := c.Get("token")
	if !exists {
		c.Error(errors.NewNonStandardError(fmt.Errorf("token不存在")))
		c.JSON(http.StatusBadRequest, gin.H{"error": "token不存在"})
		return
	}
	token := vtoken.(string)

	req := &getAdminBookListRequest{}
	if err := c.ShouldBindQuery(req); err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrorStringControllerRequestBindFailed})
		return
	}

	resp, err := getAdminBookListService(req, token, c.ClientIP())
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf(ErrorStringControllerServiceFailed, "图书列表")})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func getAdminBookInfoController(c *gin.Context) {
	vtoken, exists := c.Get("token")
	if !exists {
		c.Error(errors.NewNonStandardError(fmt.Errorf("token不存在")))
		c.JSON(http.StatusBadRequest, gin.H{"error": "token不存在"})
		return
	}
	token := vtoken.(string)

	req := &getAdminBookInfoRequest{}
	if err := c.ShouldBindQuery(req); err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrorStringControllerRequestBindFailed})
		return
	}

	resp, err := getAdminBookInfoService(req, token, c.ClientIP())
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf(ErrorStringControllerServiceFailed, "图书信息")})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func putAdminBookUpdateController(c *gin.Context) {
	vtoken, exists := c.Get("token")
	if !exists {
		c.Error(errors.NewNonStandardError(fmt.Errorf("token不存在")))
		c.JSON(http.StatusBadRequest, gin.H{"error": "token不存在"})
		return
	}
	token := vtoken.(string)

	req := &putAdminBookUpdateRequest{}
	if err := c.ShouldBindJSON(req); err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrorStringControllerRequestBindFailed})
		return
	}

	if err := validate.Validate(req); err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrorStringControllerRequestValidateFailed})
		return
	}

	err := putAdminBookUpdateService(req, token, c.ClientIP())
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf(ErrorStringControllerServiceFailed, "更新图书")})
		return
	}

	c.JSON(http.StatusOK, nil)
}

func deleteAdminBookDeleteController(c *gin.Context) {
	vtoken, exists := c.Get("token")
	if !exists {
		c.Error(errors.NewNonStandardError(fmt.Errorf("token不存在")))
		c.JSON(http.StatusBadRequest, gin.H{"error": "token不存在"})
		return
	}
	token := vtoken.(string)

	req := &deleteAdminBookDeleteRequest{}
	if err := c.ShouldBindQuery(req); err != nil {
		c.Error(errors.NewNonStandardError(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := deleteAdminBookDeleteService(req, token, c.ClientIP())
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf(ErrorStringControllerServiceFailed, "删除图书")})
		return
	}

	c.JSON(http.StatusOK, nil)
}
