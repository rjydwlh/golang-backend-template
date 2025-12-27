package auth

type LoginResponse struct {
	UserId   int    `json:"userId"`
	UserName string `json:"userName"`
	Error    string `json:"error"`
	Token    string `json:"token"`
}

type RegisterResponse struct {
	UserID int64  `json:"userID"`
	Token  string `json:"token"`
	Error  string `json:"error"`
}
