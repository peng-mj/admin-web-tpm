package api

// Config represents the API configuration
type Config struct {
	JWTSecret   string
	ExpireHours int
}
