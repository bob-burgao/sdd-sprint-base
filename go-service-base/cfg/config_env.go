package cfg

type Environment struct {
	// Server
	ServerPort  string `env:"SERVER_PORT"  envDefault:"8080"`
	ServerHost  string `env:"SERVER_HOST"  envDefault:"0.0.0.0"`
	ServiceName string `env:"SERVICE_NAME" envDefault:"go-service-base"`
	Environment string `env:"ENVIRONMENT"  envDefault:"development"`
	LogLevel    string `env:"LOG_LEVEL"    envDefault:"info"`

	// PostgreSQL
	PostgresDSN string `env:"POSTGRES_DSN" envDefault:"postgres://postgres:postgres@localhost:5432/app_db?sslmode=disable"`

	// Redis
	RedisAddr     string `env:"REDIS_ADDR"     envDefault:"localhost:6379"`
	RedisPassword string `env:"REDIS_PASSWORD" envDefault:""`
	RedisDB       int    `env:"REDIS_DB"       envDefault:"0"`

	// Auth
	JWTSecretKey          string `env:"JWT_SECRET_KEY"           envDefault:"supersecretkey"`
	JWTAccessTokenExpiry  int    `env:"JWT_ACCESS_TOKEN_EXPIRY"  envDefault:"15"`
	JWTRefreshTokenExpiry int    `env:"JWT_REFRESH_TOKEN_EXPIRY" envDefault:"43200"`
	InternalServiceAPIKey string `env:"INTERNAL_SERVICE_API_KEY" envDefault:""`
}
