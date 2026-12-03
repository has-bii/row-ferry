package user

type createRequest struct {
	Email       string `json:"email"`
	DisplayName string `json:"displayName"`
	Password    string `json:"password"`
	Role        string `json:"role"`
}

type updateRequest struct {
	Email       *string `json:"email"`
	DisplayName *string `json:"displayName"`
	Role        *Role   `json:"role"`
}

type setPasswordRequest struct {
	Password string `json:"password"`
}

type userResponse struct {
	ID          int64  `json:"id"`
	Email       string `json:"email"`
	DisplayName string `json:"displayName"`
	Role        Role   `json:"role"`
	Disabled    bool   `json:"disabled"`
}

func toResponse(u User) userResponse {
	return userResponse{ID: u.ID, Email: u.Email, DisplayName: u.DisplayName, Role: u.Role, Disabled: u.Disabled()}
}
