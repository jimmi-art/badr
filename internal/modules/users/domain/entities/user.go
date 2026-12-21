package entities

type User struct {
	ID       int64
	Name     string
	Nickname string // empty when no nickname is available
}

// DisplayName is how a user is presented: "Name is Nickname", or just the name.
func (u User) DisplayName() string {
	if u.Nickname == "" {
		return u.Name
	}
	return u.Name + " is " + u.Nickname
}
