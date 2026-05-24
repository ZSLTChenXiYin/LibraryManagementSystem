package httpserv

import (
	"fmt"
	"time"

	"LibraryManagementSystem/core/captcha"
	"LibraryManagementSystem/core/hash"
	"LibraryManagementSystem/core/jwt"
	"LibraryManagementSystem/core/log"
	"LibraryManagementSystem/core/repository"
	"LibraryManagementSystem/core/validate"
	"LibraryManagementSystem/pkg/errors"
)

func postApiCaptchaEmailService(req *postApiCaptchaEmailRequest) error {
	email_captcha := captcha.GenerateCaptcha()

	content, err := captcha.GenerateEmailContent(email_captcha)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	err = captcha.SendEmail(req.Email, content)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	err = repository.CreateEmailCaptcha(req.Email, email_captcha, req.Type)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	return nil
}

func postApiUserRegisterService(req *postApiUserRegisterRequest) error {
	captchas, err := repository.FindEmailCaptcha(req.Email, validate.CAPTCHA_REGISTER)
	if err != nil {
		return errors.NewNonStandardError(err)
	}
	if len(captchas) == 0 {
		return errors.NewNonStandardError(fmt.Errorf("邮箱验证码不存在"))
	}

	ok := false
	for _, captcha := range captchas {
		if captcha.Captcha == req.Captcha {
			err = repository.UpdatesEmailCaptchaUsedAt(captcha.ID)
			if err != nil {
				return errors.NewNonStandardError(err)
			}
			ok = true
			break
		}
	}
	if !ok {
		return errors.NewNonStandardError(fmt.Errorf("邮箱验证码已过期或输入错误"))
	}

	password_hash, err := hash.PasswordHasher().Hash(req.Password)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	err = repository.CreateUser(req.Username, req.Email, password_hash, 0, req.Phone)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	return nil
}

func postApiUserLoginService(req *postApiUserLoginRequest, client_ip string) (*postApiUserLoginResponse, error) {
	resp := &postApiUserLoginResponse{}

	user, err := repository.FirstUserByEmail(req.Email)
	if err != nil {
		return nil, errors.NewNonStandardError(err)
	}
	if user == nil {
		return nil, errors.NewNonStandardError(fmt.Errorf("用户不存在"))
	}

	resp.LastLoginAt = user.LastLoginAt.Unix()

	if (req.Password != nil && req.Captcha == nil) || (req.Password != nil && req.Captcha != nil) {
		err = hash.PasswordHasher().Compare(*req.Password, user.PasswordHash)
		if err != nil {
			return nil, errors.NewNonStandardError(err)
		}
	} else if req.Password == nil && req.Captcha != nil {
		captchas, err := repository.FindEmailCaptcha(req.Email, validate.CAPTCHA_LOGIN)
		if err != nil {
			return nil, errors.NewNonStandardError(err)
		}
		if len(captchas) == 0 {
			return nil, errors.NewNonStandardError(fmt.Errorf("邮箱验证码不存在"))
		}

		ok := false
		for _, captcha := range captchas {
			if captcha.Captcha == *(req.Captcha) {
				err = repository.UpdatesEmailCaptchaUsedAt(captcha.ID)
				if err != nil {
					return nil, errors.NewNonStandardError(err)
				}
				ok = true
				break
			}
		}
		if !ok {
			return nil, errors.NewNonStandardError(fmt.Errorf("邮箱验证码已过期或输入错误"))
		}
	} else {
		return nil, errors.NewNonStandardError(fmt.Errorf("登录方式错误"))
	}

	token, err := jwt.JWTGenerator().Create(jwt.NewJWTUserMap(user.ID, client_ip))
	if err != nil {
		return nil, errors.NewNonStandardError(err)
	}

	err = repository.UpdatesUserLoginInfo(
		user.ID,
		time.Now(),
		time.Now(),
	)
	if err != nil {
		return nil, errors.NewNonStandardError(err)
	}

	resp.Token = token

	return resp, nil
}

func postApiUserRefreshService(token string, client_ip string) (*postApiUserRefreshResponse, error) {
	resp := &postApiUserRefreshResponse{}

	jwt_user_map, err := jwt.JWTGenerator().Parse(token)
	if err != nil {
		return nil, errors.NewNonStandardError(err)
	}

	jwt_user := jwt.NewJWTUserWithJWTUserMap(jwt_user_map)
	if jwt_user.ID == 0 {
		return nil, errors.NewNonStandardError(fmt.Errorf("用户不存在"))
	}
	if jwt_user.IP != client_ip {
		return nil, errors.NewNonStandardError(fmt.Errorf("用户IP不匹配"))
	}

	resp.LastLoginAt = jwt_user.ExpiredAt.Unix()

	new_token, err := jwt.JWTGenerator().Refresh(token)
	if err != nil {
		return nil, errors.NewNonStandardError(err)
	}

	err = repository.UpdatesUserLoginInfo(jwt_user.ID, jwt_user.ExpiredAt, time.Now())
	if err != nil {
		return nil, errors.NewNonStandardError(err)
	}

	resp.Token = new_token

	return resp, nil
}

func postApiUserLogoutService(token string, client_ip string) error {
	jwt_user_map, err := jwt.JWTGenerator().Parse(token)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	jwt_user := jwt.NewJWTUserWithJWTUserMap(jwt_user_map)
	if jwt_user.ID == 0 {
		return errors.NewNonStandardError(fmt.Errorf("用户不存在"))
	}
	if jwt_user.IP != client_ip {
		return errors.NewNonStandardError(fmt.Errorf("用户IP不匹配"))
	}

	expired_at, err := repository.PluckUserExpiredAt(jwt_user.ID)
	if err != nil {
		return errors.NewNonStandardError(err)
	}
	if jwt_user.ExpiredAt.Before(expired_at) {
		return errors.NewNonStandardError(fmt.Errorf("用户已过期"))
	}

	err = repository.UpdatesUserLoginInfo(jwt_user.ID, jwt_user.ExpiredAt, time.Time{})
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	return nil
}

func getApiUserInfoService(token string, client_ip string) (*postApiUserInfoResponse, error) {
	resp := &postApiUserInfoResponse{}

	jwt_user_map, err := jwt.JWTGenerator().Parse(token)
	if err != nil {
		return nil, errors.NewNonStandardError(err)
	}

	jwt_user := jwt.NewJWTUserWithJWTUserMap(jwt_user_map)
	if jwt_user.ID == 0 {
		return nil, errors.NewNonStandardError(fmt.Errorf("用户不存在"))
	}
	if jwt_user.IP != client_ip {
		return nil, errors.NewNonStandardError(fmt.Errorf("用户IP不匹配"))
	}

	expired_at, err := repository.PluckUserExpiredAt(jwt_user.ID)
	if err != nil {
		return nil, errors.NewNonStandardError(err)
	}
	if jwt_user.ExpiredAt.Before(expired_at) {
		return nil, errors.NewNonStandardError(fmt.Errorf("用户已过期"))
	}

	user, err := repository.FirstUser(jwt_user.ID)
	if err != nil {
		return nil, errors.NewNonStandardError(err)
	}

	resp.Email = user.Email
	if user.Phone != nil {
		resp.Phone = *(user.Phone)
	}
	resp.MaxBorrow = user.MaxBorrow
	resp.BorrowCount = user.BorrowCount
	resp.LastLoginAt = user.LastLoginAt.Unix()

	return resp, nil
}

func putApiUserUpdateService(req *putApiUserUpdateRequest, token string, client_ip string) error {
	jwt_user_map, err := jwt.JWTGenerator().Parse(token)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	jwt_user := jwt.NewJWTUserWithJWTUserMap(jwt_user_map)
	if jwt_user.ID == 0 {
		return errors.NewNonStandardError(fmt.Errorf("用户不存在"))
	}
	if jwt_user.IP != client_ip {
		return errors.NewNonStandardError(fmt.Errorf("用户IP不匹配"))
	}

	expired_at, err := repository.PluckUserExpiredAt(jwt_user.ID)
	if err != nil {
		return errors.NewNonStandardError(err)
	}
	if jwt_user.ExpiredAt.Before(expired_at) {
		return errors.NewNonStandardError(fmt.Errorf("用户已过期"))
	}

	err = repository.UpdatesUserInfo(jwt_user.ID, req.Phone, -1, -1, -1)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	return nil
}

func putApiUserPasswordService(req *putApiUserPasswordRequest, token string, client_ip string) error {
	jwt_user_map, err := jwt.JWTGenerator().Parse(token)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	jwt_user := jwt.NewJWTUserWithJWTUserMap(jwt_user_map)
	if jwt_user.ID == 0 {
		return errors.NewNonStandardError(fmt.Errorf("用户不存在"))
	}
	if jwt_user.IP != client_ip {
		return errors.NewNonStandardError(fmt.Errorf("用户IP不匹配"))
	}

	expired_at, err := repository.PluckUserExpiredAt(jwt_user.ID)
	if err != nil {
		return errors.NewNonStandardError(err)
	}
	if jwt_user.ExpiredAt.Before(expired_at) {
		return errors.NewNonStandardError(fmt.Errorf("用户已过期"))
	}

	user, err := repository.FirstUser(jwt_user.ID)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	captchas, err := repository.FindEmailCaptcha(user.Email, validate.CAPTCHA_RESET_PASSWORD)
	if err != nil {
		return errors.NewNonStandardError(err)
	}
	if len(captchas) == 0 {
		return errors.NewNonStandardError(fmt.Errorf("邮箱验证码不存在"))
	}

	ok := false
	for _, captcha := range captchas {
		if captcha.Captcha == req.Captcha {
			err = repository.UpdatesEmailCaptchaUsedAt(captcha.ID)
			if err != nil {
				return errors.NewNonStandardError(err)
			}
			ok = true
			break
		}
	}
	if !ok {
		return errors.NewNonStandardError(fmt.Errorf("邮箱验证码已过期或输入错误"))
	}

	err = hash.PasswordHasher().Compare(req.OldPassword, user.PasswordHash)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	password_hash, err := hash.PasswordHasher().Hash(req.NewPassword)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	err = repository.UpdatesUserPasswordHash(jwt_user.ID, password_hash)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	return nil
}

func deleteApiUserDeleteService(token string, client_ip string) error {
	jwt_user_map, err := jwt.JWTGenerator().Parse(token)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	jwt_user := jwt.NewJWTUserWithJWTUserMap(jwt_user_map)
	if jwt_user.ID == 0 {
		return errors.NewNonStandardError(fmt.Errorf("用户不存在"))
	}
	if jwt_user.IP != client_ip {
		return errors.NewNonStandardError(fmt.Errorf("用户IP不匹配"))
	}

	expired_at, err := repository.PluckUserExpiredAt(jwt_user.ID)
	if err != nil {
		return errors.NewNonStandardError(err)
	}
	if jwt_user.ExpiredAt.Before(expired_at) {
		return errors.NewNonStandardError(fmt.Errorf("用户已过期"))
	}

	err = repository.DeleteUser(jwt_user.ID)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	return nil
}

func postApiBookBorrowService(req *postApiBookBorrowRequest, token string, client_ip string) error {
	jwt_user_map, err := jwt.JWTGenerator().Parse(token)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	jwt_user := jwt.NewJWTUserWithJWTUserMap(jwt_user_map)
	if jwt_user.ID == 0 {
		return errors.NewNonStandardError(fmt.Errorf("用户不存在"))
	}
	if jwt_user.IP != client_ip {
		return errors.NewNonStandardError(fmt.Errorf("用户IP不匹配"))
	}

	expired_at, err := repository.PluckUserExpiredAt(jwt_user.ID)
	if err != nil {
		return errors.NewNonStandardError(err)
	}
	if jwt_user.ExpiredAt.Before(expired_at) {
		return errors.NewNonStandardError(fmt.Errorf("用户已过期"))
	}

	user, err := repository.FirstUser(jwt_user.ID)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	if user.BorrowCount >= user.MaxBorrow {
		return errors.NewNonStandardError(fmt.Errorf("已借阅数量已达上限"))
	}

	book, err := repository.FirstBookByISBN(req.ISBN)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	err = repository.CreateBorrow(jwt_user.ID, book.ID)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	err = repository.UpdatesUserInfo(jwt_user.ID, nil, -1, -1, int(user.BorrowCount+1))
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	err = repository.UpdatesBookCopies(book.ID, -1, int(book.AvailableCopies-1))
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	return nil
}

func putApiBookRenewService(req *putApiBookRenewRequest, token string, client_ip string) error {
	jwt_user_map, err := jwt.JWTGenerator().Parse(token)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	jwt_user := jwt.NewJWTUserWithJWTUserMap(jwt_user_map)
	if jwt_user.ID == 0 {
		return errors.NewNonStandardError(fmt.Errorf("用户不存在"))
	}
	if jwt_user.IP != client_ip {
		return errors.NewNonStandardError(fmt.Errorf("用户IP不匹配"))
	}

	expired_at, err := repository.PluckUserExpiredAt(jwt_user.ID)
	if err != nil {
		return errors.NewNonStandardError(err)
	}
	if jwt_user.ExpiredAt.Before(expired_at) {
		return errors.NewNonStandardError(fmt.Errorf("用户已过期"))
	}

	book, err := repository.FirstBookByISBN(req.ISBN)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	borrow, err := repository.FirstBorrowByUserIDAndBookID(jwt_user.ID, book.ID)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	due_time := borrow.DueAt.AddDate(0, 1, 0)

	err = repository.UpdatesBorrowInfo(borrow.ID, &due_time, nil, int(borrow.RenewCount+1))
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	return nil
}

func putApiBookReturnService(req *putApiBookReturnRequest, token string, client_ip string) error {
	jwt_user_map, err := jwt.JWTGenerator().Parse(token)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	jwt_user := jwt.NewJWTUserWithJWTUserMap(jwt_user_map)
	if jwt_user.ID == 0 {
		return errors.NewNonStandardError(fmt.Errorf("用户不存在"))
	}
	if jwt_user.IP != client_ip {
		return errors.NewNonStandardError(fmt.Errorf("用户IP不匹配"))
	}

	expired_at, err := repository.PluckUserExpiredAt(jwt_user.ID)
	if err != nil {
		return errors.NewNonStandardError(err)
	}
	if jwt_user.ExpiredAt.Before(expired_at) {
		return errors.NewNonStandardError(fmt.Errorf("用户已过期"))
	}

	user, err := repository.FirstUser(jwt_user.ID)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	book, err := repository.FirstBookByISBN(req.ISBN)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	borrow, err := repository.FirstBorrowByUserIDAndBookID(jwt_user.ID, book.ID)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	return_time := time.Now()

	err = repository.UpdatesBorrowInfo(borrow.ID, nil, &return_time, -1)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	err = repository.UpdatesUserInfo(jwt_user.ID, nil, -1, -1, int(user.BorrowCount-1))
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	err = repository.UpdatesBookCopies(book.ID, -1, int(book.AvailableCopies+1))
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	return nil
}

func getApiBookHistoryService(token string, client_ip string) ([]postApiBookHistoryResponse, error) {
	var resp []postApiBookHistoryResponse

	jwt_user_map, err := jwt.JWTGenerator().Parse(token)
	if err != nil {
		return nil, errors.NewNonStandardError(err)
	}

	jwt_user := jwt.NewJWTUserWithJWTUserMap(jwt_user_map)
	if jwt_user.ID == 0 {
		return nil, errors.NewNonStandardError(fmt.Errorf("用户不存在"))
	}
	if jwt_user.IP != client_ip {
		return nil, errors.NewNonStandardError(fmt.Errorf("用户IP不匹配"))
	}

	expired_at, err := repository.PluckUserExpiredAt(jwt_user.ID)
	if err != nil {
		return nil, errors.NewNonStandardError(err)
	}
	if jwt_user.ExpiredAt.Before(expired_at) {
		return nil, errors.NewNonStandardError(fmt.Errorf("用户已过期"))
	}

	borrows, err := repository.FindBorrow(jwt_user.ID)
	if err != nil {
		return nil, errors.NewNonStandardError(err)
	}

	resp = make([]postApiBookHistoryResponse, len(borrows))
	for index, borrow := range borrows {
		book, err := repository.FirstBook(borrow.BookID)
		if err != nil {
			return nil, errors.NewNonStandardError(err)
		}

		resp[index] = postApiBookHistoryResponse{
			Title:      book.Title,
			Author:     book.Author,
			ISBN:       book.ISBN,
			BorrowAt:   borrow.BorrowAt.Unix(),
			DueAt:      borrow.DueAt.Unix(),
			RenewCount: borrow.RenewCount,
		}
		if borrow.ReturnAt != nil {
			resp[index].ReturnAt = borrow.ReturnAt.Unix()
		}
	}

	return resp, nil
}

func getApiStatisticsHotService() ([]getApiStatisticsHotResponse, error) {
	var resp []getApiStatisticsHotResponse

	books, borrow_counts, err := repository.FindBooksByBorrowCount(1, 10)
	if err != nil {
		return nil, err
	}

	resp = make([]getApiStatisticsHotResponse, len(books))
	for index, book := range books {
		resp[index] = getApiStatisticsHotResponse{
			Title:           book.Title,
			Author:          book.Author,
			ISBN:            book.ISBN,
			Category:        book.Category,
			TotalCopies:     book.TotalCopies,
			AvailableCopies: book.AvailableCopies,
			BorrowCount:     borrow_counts[index],
		}
	}

	return resp, nil
}

func getApiHealthService(token string, client_ip string) error {
	jwt_user_map, err := jwt.JWTGenerator().Parse(token)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	jwt_user := jwt.NewJWTUserWithJWTUserMap(jwt_user_map)
	if jwt_user.ID == 0 {
		return errors.NewNonStandardError(fmt.Errorf("用户不存在"))
	}
	if jwt_user.IP != client_ip {
		return errors.NewNonStandardError(fmt.Errorf("用户IP不匹配"))
	}

	expired_at, err := repository.PluckUserExpiredAt(jwt_user.ID)
	if err != nil {
		return errors.NewNonStandardError(err)
	}
	if jwt_user.ExpiredAt.Before(expired_at) {
		return errors.NewNonStandardError(fmt.Errorf("用户已过期"))
	}

	user, err := repository.FirstUser(jwt_user.ID)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	if user.Permission != validate.USER_PERMISSION_ADMIN {
		return errors.NewNonStandardError(fmt.Errorf("用户权限不足"))
	}

	return nil
}

func postAdminBookAddService(req *postAdminBookAddRequest, token string, client_ip string) error {
	if req.AvailableCopies != req.TotalCopies {
		req.AvailableCopies = req.TotalCopies
	}

	jwt_user_map, err := jwt.JWTGenerator().Parse(token)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	jwt_user := jwt.NewJWTUserWithJWTUserMap(jwt_user_map)
	if jwt_user.ID == 0 {
		return errors.NewNonStandardError(fmt.Errorf("用户不存在"))
	}
	if jwt_user.IP != client_ip {
		return errors.NewNonStandardError(fmt.Errorf("用户IP不匹配"))
	}

	expired_at, err := repository.PluckUserExpiredAt(jwt_user.ID)
	if err != nil {
		return errors.NewNonStandardError(err)
	}
	if jwt_user.ExpiredAt.Before(expired_at) {
		return errors.NewNonStandardError(fmt.Errorf("用户已过期"))
	}

	user, err := repository.FirstUser(jwt_user.ID)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	if user.Permission != validate.USER_PERMISSION_ADMIN {
		return errors.NewNonStandardError(fmt.Errorf("用户权限不足"))
	}

	err = repository.CreateBook(
		req.Title,
		req.Author,
		req.ISBN,
		req.Category,
		req.TotalCopies,
		req.AvailableCopies,
	)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	return nil
}

func getAdminBookListService(req *getAdminBookListRequest, token string, client_ip string) ([]getAdminBookListResponse, error) {
	var resp []getAdminBookListResponse

	jwt_user_map, err := jwt.JWTGenerator().Parse(token)
	if err != nil {
		return nil, errors.NewNonStandardError(err)
	}

	jwt_user := jwt.NewJWTUserWithJWTUserMap(jwt_user_map)
	if jwt_user.ID == 0 {
		return nil, errors.NewNonStandardError(fmt.Errorf("用户不存在"))
	}
	if jwt_user.IP != client_ip {
		return nil, errors.NewNonStandardError(fmt.Errorf("用户IP不匹配"))
	}

	expired_at, err := repository.PluckUserExpiredAt(jwt_user.ID)
	if err != nil {
		return nil, errors.NewNonStandardError(err)
	}
	if jwt_user.ExpiredAt.Before(expired_at) {
		return nil, errors.NewNonStandardError(fmt.Errorf("用户已过期"))
	}

	user, err := repository.FirstUser(jwt_user.ID)
	if err != nil {
		return nil, errors.NewNonStandardError(err)
	}

	if user.Permission != validate.USER_PERMISSION_ADMIN {
		return nil, errors.NewNonStandardError(fmt.Errorf("用户权限不足"))
	}

	books, err := repository.FindBook(req.Page, req.Size)
	if err != nil {
		return nil, errors.NewNonStandardError(err)
	}

	resp = make([]getAdminBookListResponse, len(books))
	for index, book := range books {
		resp[index] = getAdminBookListResponse{
			ID:              book.ID,
			Title:           book.Title,
			Author:          book.Author,
			ISBN:            book.ISBN,
			Category:        book.Category,
			TotalCopies:     book.TotalCopies,
			AvailableCopies: book.AvailableCopies,
			CreatedAt:       book.CreatedAt.Unix(),
			UpdatedAt:       book.UpdatedAt.Unix(),
		}
	}

	return resp, nil
}

func getAdminBookInfoService(req *getAdminBookInfoRequest, token string, client_ip string) (*getAdminBookInfoResponse, error) {
	resp := &getAdminBookInfoResponse{}

	jwt_user_map, err := jwt.JWTGenerator().Parse(token)
	if err != nil {
		return nil, errors.NewNonStandardError(err)
	}

	jwt_user := jwt.NewJWTUserWithJWTUserMap(jwt_user_map)
	if jwt_user.ID == 0 {
		return nil, errors.NewNonStandardError(fmt.Errorf("用户不存在"))
	}
	if jwt_user.IP != client_ip {
		return nil, errors.NewNonStandardError(fmt.Errorf("用户IP不匹配"))
	}

	expired_at, err := repository.PluckUserExpiredAt(jwt_user.ID)
	if err != nil {
		return nil, errors.NewNonStandardError(err)
	}
	if jwt_user.ExpiredAt.Before(expired_at) {
		return nil, errors.NewNonStandardError(fmt.Errorf("用户已过期"))
	}

	user, err := repository.FirstUser(jwt_user.ID)
	if err != nil {
		return nil, errors.NewNonStandardError(err)
	}

	if user.Permission != validate.USER_PERMISSION_ADMIN {
		return nil, errors.NewNonStandardError(fmt.Errorf("用户权限不足"))
	}

	borrow_count, err := repository.CountBookBorrow(req.BookID)
	if err != nil {
		return nil, errors.NewNonStandardError(err)
	}

	book, err := repository.FirstBook(req.BookID)
	if err != nil {
		return nil, errors.NewNonStandardError(err)
	}

	resp.Title = book.Title
	resp.Author = book.Author
	resp.ISBN = book.ISBN
	resp.Category = book.Category
	resp.TotalCopies = book.TotalCopies
	resp.AvailableCopies = book.AvailableCopies
	resp.BorrowCount = borrow_count
	resp.CreatedAt = book.CreatedAt.Unix()
	resp.UpdatedAt = book.UpdatedAt.Unix()

	return resp, nil
}

func putAdminBookUpdateService(req *putAdminBookUpdateRequest, token string, client_ip string) error {
	jwt_user_map, err := jwt.JWTGenerator().Parse(token)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	jwt_user := jwt.NewJWTUserWithJWTUserMap(jwt_user_map)
	if jwt_user.ID == 0 {
		return errors.NewNonStandardError(fmt.Errorf("用户不存在"))
	}
	if jwt_user.IP != client_ip {
		return errors.NewNonStandardError(fmt.Errorf("用户IP不匹配"))
	}

	expired_at, err := repository.PluckUserExpiredAt(jwt_user.ID)
	if err != nil {
		return errors.NewNonStandardError(err)
	}
	if jwt_user.ExpiredAt.Before(expired_at) {
		return errors.NewNonStandardError(fmt.Errorf("用户已过期"))
	}

	user, err := repository.FirstUser(jwt_user.ID)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	if user.Permission != validate.USER_PERMISSION_ADMIN {
		return errors.NewNonStandardError(fmt.Errorf("用户权限不足"))
	}

	total_copies := -1
	if req.TotalCopies != nil {
		total_copies = int(*req.TotalCopies)
	}

	available_copies := -1
	if req.AvailableCopies != nil {
		available_copies = int(*req.AvailableCopies)
	}

	log.StdLogger().Debugf("更新图书信息: %v", req)

	err = repository.UpdatesBook(
		req.BookID,
		req.Title,
		req.Author,
		req.ISBN,
		req.Category,
		total_copies,
		available_copies,
	)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	return nil
}

func deleteAdminBookDeleteService(req *deleteAdminBookDeleteRequest, token string, client_ip string) error {
	jwt_user_map, err := jwt.JWTGenerator().Parse(token)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	jwt_user := jwt.NewJWTUserWithJWTUserMap(jwt_user_map)
	if jwt_user.ID == 0 {
		return errors.NewNonStandardError(fmt.Errorf("用户不存在"))
	}
	if jwt_user.IP != client_ip {
		return errors.NewNonStandardError(fmt.Errorf("用户IP不匹配"))
	}

	expired_at, err := repository.PluckUserExpiredAt(jwt_user.ID)
	if err != nil {
		return errors.NewNonStandardError(err)
	}
	if jwt_user.ExpiredAt.Before(expired_at) {
		return errors.NewNonStandardError(fmt.Errorf("用户已过期"))
	}

	user, err := repository.FirstUser(jwt_user.ID)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	if user.Permission != validate.USER_PERMISSION_ADMIN {
		return errors.NewNonStandardError(fmt.Errorf("用户权限不足"))
	}

	err = repository.DeleteBook(req.BookID)
	if err != nil {
		return errors.NewNonStandardError(err)
	}

	return nil
}
