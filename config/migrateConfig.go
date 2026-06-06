package config

func MigrateConfig() {
	DB.AutoMigrate()
}
