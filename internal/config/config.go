package config

type Config struct {
	JWTSecret            string
	MessageEncryptionKey string
	MongoDB              MongoDB
}

type MongoDB struct {
	Host     string
	Port     int
	User     string
	Password string
}
