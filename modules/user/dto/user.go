package dto

type UserDTO struct {
	FirstName string `json:"first_name" validate:"required,min=2,max=200"`
	LastName  string `json:"last_name" validate:"required,min=2,max=200"`
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,min=8,max=128"`
}

// UpdateProfileDTO uses pointers to distinguish omitted fields from supplied values.
type UpdateProfileDTO struct {
	FirstName *string `json:"first_name" validate:"omitempty,min=2,max=200"`
	LastName  *string `json:"last_name" validate:"omitempty,min=2,max=200"`
}
