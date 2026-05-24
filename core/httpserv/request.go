package httpserv

type postApiCaptchaEmailRequest struct {
	Email string `json:"email" validate:"required,email"`
	Type  uint   `json:"type" validate:"captcha"`
}

type postApiUserRegisterRequest struct {
	Username string  `json:"username" validate:"required,min=1,max=255"`
	Email    string  `json:"email" validate:"required,email,min=1,max=255"`
	Password string  `json:"password" validate:"required,min=1,max=64"`
	Captcha  string  `json:"captcha" validate:"required,len=4"`
	Phone    *string `json:"phone" validate:"omitempty,max=255"`
}

type postApiUserLoginRequest struct {
	Email    string  `json:"email" validate:"required,email,min=1,max=255"`
	Password *string `json:"password" validate:"omitempty,max=64"`
	Captcha  *string `json:"captcha" validate:"omitempty,len=4"`
}

type putApiUserUpdateRequest struct {
	Phone *string `json:"phone" validate:"omitempty,max=255"`
}

type putApiUserPasswordRequest struct {
	OldPassword string `json:"old_password" validate:"min=1,max=64"`
	NewPassword string `json:"new_password" validate:"min=1,max=64"`
	Captcha     string `json:"captcha" validate:"len=4"`
}

type postApiBookBorrowRequest struct {
	ISBN string `json:"isbn" validate:"required,len=13"`
}

type putApiBookRenewRequest struct {
	ISBN string `json:"isbn" validate:"required,len=13"`
}

type putApiBookReturnRequest struct {
	ISBN string `json:"isbn" validate:"required,len=13"`
}

type postAdminBookAddRequest struct {
	Title           string `json:"title" validate:"required,min=1,max=255"`
	Author          string `json:"author" validate:"required,min=1,max=255"`
	ISBN            string `json:"isbn" validate:"required,len=13"`
	Category        string `json:"category" validate:"required,min=1,max=255"`
	TotalCopies     uint   `json:"total_copies"`
	AvailableCopies uint   `json:"available_copies"`
}

type getAdminBookListRequest struct {
	Page uint `form:"page" binding:"required,min=1"`
	Size uint `form:"size" binding:"required,min=1,max=100"`
}

type getAdminBookInfoRequest struct {
	BookID uint `form:"book_id" binding:"required,min=1"`
}

type putAdminBookUpdateRequest struct {
	BookID          uint    `json:"book_id" validate:"required,min=1"`
	Title           *string `json:"title" validate:"omitempty,max=255"`
	Author          *string `json:"author" validate:"omitempty,max=255"`
	ISBN            *string `json:"isbn" validate:"omitempty,len=13"`
	Category        *string `json:"category" validate:"omitempty,max=255"`
	TotalCopies     *uint   `json:"total_copies"`
	AvailableCopies *uint   `json:"available_copies"`
}

type deleteAdminBookDeleteRequest struct {
	BookID uint `form:"book_id" binding:"required,min=1"`
}
