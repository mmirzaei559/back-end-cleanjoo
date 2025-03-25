package request

type UserCreateRequest struct {
	FirstName string `json:"first_name" validate:"required"`
	LastName  string `json:"last_name" validate:"required"`
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,min=8,max=64"`
	Phone     string `json:"phone" validate:"required,numeric,min=11,max=11"`
	Address   string `json:"address"`
}

type UserUpdateRequest struct {
	FirstName string `json:"first_name" validate:"required"`
	LastName  string `json:"last_name" validate:"required"`
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,min=8,max=64"`
	Phone     string `json:"phone" validate:"required,numeric,min=11,max=11"`
	Address   string `json:"address"`
}

type UserEmailRequest struct {
	Email string `json:"email" validate:"required"`
}
