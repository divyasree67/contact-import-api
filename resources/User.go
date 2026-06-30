package resources

import (
	"sync"
	"time"

	appconfig "github.com/divyasree67/contact-import-api/api/config"
	"github.com/divyasree67/contact-import-api/storage"
	memorystore "github.com/divyasree67/contact-import-api/storage/memory"
)

var (
	cfgOnce sync.Once
	cfg     appconfig.Config

	userOnce        sync.Once
	userDataStorage storage.UserStore

	userSessionOnce    sync.Once
	userSessionStorage storage.SessionStore
)

type User struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
}

func NewUser(user storage.User) User {
	return User{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		Phone:     user.Phone,
		Active:    user.Active,
		CreatedAt: user.CreatedAt,
	}
}

func GetCFG() appconfig.Config {
	cfgOnce.Do(func() {
		cfg = appconfig.GetBaseConfig()
	})
	return cfg
}

func initUser() {
	userOnce.Do(func() {
		_ = GetCFG().User.UserStorage
		userDataStorage = memorystore.NewUserStore()
	})
}

func GetUserDataStorage() storage.UserStore {
	initUser()
	return userDataStorage
}

func initUserSession() {
	userSessionOnce.Do(func() {
		_ = GetCFG().User.SessionStorage
		userSessionStorage = memorystore.NewSessionStore()
	})
}

func GetUserSessionDataStorage() storage.SessionStore {
	initUserSession()
	return userSessionStorage
}
