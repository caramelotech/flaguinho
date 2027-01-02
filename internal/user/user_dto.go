package user

type CreateUserDto struct {
	Email    string  `json:"email"`
	Password string  `json:"password"`
	Owner    bool    `json:"owner"`
	Grants   []Grant `json:"grants"`
}

type UpdateAccessDto struct {
	Owner  bool    `json:"owner"`
	Grants []Grant `json:"grants"`
}
