package responses

// UserResponse exposes only a user's name.
type UserResponse struct {
	Name string `json:"name"`
}

// ListUsersResponse is the body returned by GET /v1/users.
type ListUsersResponse struct {
	Users []UserResponse `json:"users"`
}
