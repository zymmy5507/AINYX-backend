package models

import "time"

// User represents a row in the users table.
type User struct {
	ID   int64     `db:"id"`
	Name string    `db:"name"`
	DOB  time.Time `db:"dob"`
}

// CreateUserRequest is the validated payload for POST /users.
type CreateUserRequest struct {
	Name string `json:"name" validate:"required,min=1,max=255"`
	DOB  string `json:"dob"  validate:"required,datetime=2006-01-02"`
}

// UpdateUserRequest is the validated payload for PUT /users/:id.
type UpdateUserRequest struct {
	Name string `json:"name" validate:"required,min=1,max=255"`
	DOB  string `json:"dob"  validate:"required,datetime=2006-01-02"`
}

// UserResponse is the API response for create / update (no age field).
type UserResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	DOB  string `json:"dob"`
}

// UserDetailResponse is the API response for get / list (includes calculated age).
type UserDetailResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	DOB  string `json:"dob"`
	Age  int    `json:"age"`
}

// CalculateAge computes the number of completed years between dob and now.
// It accounts for whether the birthday has already occurred this calendar year.
func CalculateAge(dob time.Time) int {
	now := time.Now()
	years := now.Year() - dob.Year()
	// If the birthday hasn't happened yet this year, subtract one.
	if now.Month() < dob.Month() ||
		(now.Month() == dob.Month() && now.Day() < dob.Day()) {
		years--
	}
	return years
}
