package models

import (
	"time"
)

// User represents a user in the system
type User struct {
	ID        int       `json:"-"`
	Name      string    `json:"-"`
	DOB       time.Time `json:"-"`
	Age       int       `json:"-"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
}

// UserResponse represents the public API response for a user.
type UserResponse struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	DOB  string `json:"dob"`
	Age  *int   `json:"age,omitempty"`
}

// CreateUserRequest represents the request body for creating a user
type CreateUserRequest struct {
	Name string `json:"name" validate:"required,min=1,max=255"`
	DOB  string `json:"dob" validate:"required,datetime=2006-01-02"`
}

// UpdateUserRequest represents the request body for updating a user
type UpdateUserRequest struct {
	Name string `json:"name" validate:"required,min=1,max=255"`
	DOB  string `json:"dob" validate:"required,datetime=2006-01-02"`
}

// ErrorResponse represents a standard error response
type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// SuccessResponse represents a standard success response
type SuccessResponse struct {
	Data interface{} `json:"data"`
}

// NewUserResponse formats a user for the REST API.
func NewUserResponse(user *User, includeAge bool) UserResponse {
	response := UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.DOB.Format("2006-01-02"),
	}

	if includeAge {
		response.Age = &user.Age
	}

	return response
}

// NewUserResponses formats multiple users for the REST API.
func NewUserResponses(users []*User, includeAge bool) []UserResponse {
	responses := make([]UserResponse, 0, len(users))
	for _, user := range users {
		responses = append(responses, NewUserResponse(user, includeAge))
	}

	return responses
}
