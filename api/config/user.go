package config

type Storage struct {
	Name string
}

type User struct {
	UserStorage             Storage
	SessionStorage          Storage
	ContactStorage          Storage
	ContactImportJobStorage Storage
}
