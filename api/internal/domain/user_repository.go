package domain

type UserRepository interface {
	FindByEmail(email string) (*User, error)
	Create(user *User) error
}
