package domain

import (
	"app/data"
)

func GetUser(id int) data.User {
	var user data.User
	connection.First(&user)
	return user
}

// todo сделать далее
