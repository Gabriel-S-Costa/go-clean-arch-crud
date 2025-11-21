package users

import "Golang/go_clean_arch/internal/models"

type User struct {
	users []models.User
}

// inicializando a struct User
func New() *User {
	return &User{users: make([]models.User, 0)}
}

func (u User) GetAll() []models.User {
	return u.users
}

func (u User) EmailExists(email string) bool {
	for _, v := range u.users {
		if v.Email == email {
			return true
		}
	}

	return false
}

func (u *User) Add(newUser models.User) {
	u.users = append(u.users, newUser)
}
