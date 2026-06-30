package config

const (
	TableUser        = "users"
	TableUserSession = "user_sessions"
	TableContact     = "contacts"
	TableContactJob  = "contact_import_jobs"
)

func GetBaseConfig() Config {
	cfg := Default()
	cfg.User.UserStorage = Storage{Name: TableUser}
	cfg.User.SessionStorage = Storage{Name: TableUserSession}
	cfg.User.ContactStorage = Storage{Name: TableContact}
	cfg.User.ContactImportJobStorage = Storage{Name: TableContactJob}
	return cfg
}
