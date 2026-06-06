package helper

func IsAdminOrManager(role string) bool {
	return role == "admin" || role == "manager"
}
