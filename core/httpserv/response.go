package httpserv

type postApiUserLoginResponse struct {
	Token       string `json:"token"`
	LastLoginAt int64  `json:"last_login_at"` // Unix
}

type postApiUserRefreshResponse struct {
	Token       string `json:"token"`
	LastLoginAt int64  `json:"last_login_at"` // Unix
}

type postApiUserInfoResponse struct {
	Username    string `json:"username"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	MaxBorrow   uint   `json:"max_borrow"`
	BorrowCount uint   `json:"borrow_count"`
	LastLoginAt int64  `json:"last_login_at"` // Unix
}

type postApiUserAvatarResponse struct {
	Path string `json:"path"`
}

type postApiBookHistoryResponse struct {
	Title      string `json:"title"`
	Author     string `json:"author"`
	ISBN       string `json:"isbn"`
	Category   string `json:"category"`
	BorrowAt   int64  `json:"borrow_at"`
	DueAt      int64  `json:"due_at"`
	ReturnAt   int64  `json:"return_at"`
	RenewCount uint   `json:"renew_count"`
}

type getApiStatisticsHotResponse struct {
	Title           string `json:"title"`
	Author          string `json:"author"`
	ISBN            string `json:"isbn"`
	Category        string `json:"category"`
	TotalCopies     uint   `json:"total_copies"`
	AvailableCopies uint   `json:"available_copies"`
	BorrowCount     uint   `json:"borrow_count"`
}

type getAdminBookListResponse struct {
	ID              uint   `json:"id"`
	Title           string `json:"title"`
	Author          string `json:"author"`
	ISBN            string `json:"isbn"`
	Category        string `json:"category"`
	TotalCopies     uint   `json:"total_copies"`
	AvailableCopies uint   `json:"available_copies"`
	CreatedAt       int64  `json:"created_at"`
	UpdatedAt       int64  `json:"updated_at"`
}

type getAdminBookInfoResponse struct {
	Title           string `json:"title"`
	Author          string `json:"author"`
	ISBN            string `json:"isbn"`
	Category        string `json:"category"`
	TotalCopies     uint   `json:"total_copies"`
	AvailableCopies uint   `json:"available_copies"`
	BorrowCount     uint   `json:"borrow_count"`
	CreatedAt       int64  `json:"created_at"`
	UpdatedAt       int64  `json:"updated_at"`
}
