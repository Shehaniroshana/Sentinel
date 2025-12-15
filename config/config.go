package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
	Email    EmailConfig
	Security SecurityConfig
	App      AppConfig
}

type ServerConfig struct {
	Port            string
	Host            string
	ReadTimeout     string
	WriteTimeout    string
	ShutdownTimeout string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
	MaxConns int
	MinConns int
}

type JWTConfig struct {
	AccessSecret  string
	RefreshSecret string
	AccessExpire  time.Duration
	RefreshExpire time.Duration
}

type EmailConfig struct {
	SMTHost             string
	SMTPPort            int
	SMTPUserName        string
	SMTPPassword        string
	FromEmail           string
	FromName            string
	VerificationExpiry  time.Duration
	PasswordResetExpiry time.Duration
}

type SecurityConfig struct {
	BcryptCost         int
	MaxLoginAttempts   int
	LockoutDuration    time.Duration
	RateLimitPreMinute int
	AllowOrigin        []string
}

type AppConfig struct {
	Name        string
	Environment string
	LogLevel    string
	BaseUrl     string
}

func Load() (*Config, error) {
	v := viper.New()
	setDefaults(v)
	v.SetConfigFile(".env")
	viper.SetConfigType("env")
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("error reading config file : %w", err)
		}
	}

	config := &Config{
		Server: ServerConfig{
			Port:            v.GetString("SERVER_PORT"),
			Host:            v.GetString("SERVER_HOST"),
			ReadTimeout:     v.GetString("SERVER_READ_TIMEOUT"),
			WriteTimeout:    v.GetString("SERVER_WRITE_TIMEOUT"),
			ShutdownTimeout: v.GetString("SERVER_SHUTDOWN_TIMEOUT"),
		},
		Database: DatabaseConfig{
			Host:     v.GetString("DATABASE_HOST"),
			Port:     v.GetString("DATABASE_PORT"),
			User:     v.GetString("DATABASE_USER"),
			Password: v.GetString("DATABASE_PASSWORD"),
			DBName:   v.GetString("DATABASE_DBNAME"),
			SSLMode:  v.GetString("DATABASE_SSLMODE"),
			MaxConns: v.GetInt("DATABASE_MAX_CONNS"),
			MinConns: v.GetInt("DATABASE_MIN_CONNS"),
		},
		JWT: JWTConfig{
			AccessSecret:  v.GetString("JWT_ACCESS_SECRET"),
			RefreshSecret: v.GetString("JWT_REFRESH_SECRET"),
			AccessExpire:  v.GetDuration("JWT_ACCESS_EXPIRY"),
			RefreshExpire: v.GetDuration("JWT_REFRESH_EXPIRY"),
		},
		Email: EmailConfig{
			SMTHost:             v.GetString("EMAIL_SMTP_HOST"),
			SMTPPort:            v.GetInt("EMAIL_SMTP_PORT"),
			SMTPUserName:        v.GetString("EMAIL_SMTP_USERNAME"),
			SMTPPassword:        v.GetString("EMAIL_SMTP_PASSWORD"),
			FromEmail:           v.GetString("EMAIL_FROM_EMAIL"),
			FromName:            v.GetString("EMAIL_FROM_NAME"),
			VerificationExpiry:  v.GetDuration("EMAIL_VERIFICATION_EXPIRY"),
			PasswordResetExpiry: v.GetDuration("EMAIL_PASSWORD_RESET_EXPIRY"),
		},
		Security: SecurityConfig{
			BcryptCost:         v.GetInt("BCRYPT_COST"),
			MaxLoginAttempts:   v.GetInt("MAX_LOGIN_ATTEMPTS"),
			LockoutDuration:    v.GetDuration("LOCKOUT_DURATION"),
			RateLimitPreMinute: v.GetInt("RATE_LIMIT_PER_MINUTE"),
			AllowOrigin:        v.GetStringSlice("ALLOWED_ORIGINS"),
		},
		App: AppConfig{
			Name:        v.GetString("APP_NAME"),
			Environment: v.GetString("APP_ENV"),
			LogLevel:    v.GetString("LOG_LEVEL"),
			BaseUrl:     v.GetString("BASE_URL"),
		},
	}
	return config, nil
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("SERVER_PORT", "8080")
	v.SetDefault("SERVER_HOST", "0.0.0.0")
	v.SetDefault("SERVER_READ_TIMEOUT", "10s")
	v.SetDefault("SERVER_WRITE_TIMEOUT", "10s")
	v.SetDefault("SERVER_SHUTDOWN_TIMEOUT", "10s")
	v.SetDefault("DB_HOST", "localhost")
	v.SetDefault("DB_PORT", "5432")
	v.SetDefault("DB_USER", "postgres")
	v.SetDefault("DB_NAME", "auth_service")
	v.SetDefault("DB_SSLMODE", "disable")
	v.SetDefault("DB_MAX_CONNS", 25)
	v.SetDefault("DB_MIN_CONNS", 5)
	v.SetDefault("JWT_ACCESS_EXPIRY", "15m")
	v.SetDefault("JWT_REFRESH_EXPIRY", "168h")
	v.SetDefault("SMTP_PORT", 587)
	v.SetDefault("EMAIL_FROM_NAME", "Auth Service")
	v.SetDefault("EMAIL_VERIFICATION_EXPIRY", "24h")
	v.SetDefault("PASSWORD_RESET_EXPIRY", "1h")
	v.SetDefault("BCRYPT_COST", 12)
	v.SetDefault("MAX_LOGIN_ATTEMPTS", 5)
	v.SetDefault("LOCKOUT_DURATION", "15m")
	v.SetDefault("RATE_LIMIT_PER_MINUTE", 60)
	v.SetDefault("ALLOWED_ORIGINS", []string{"*"})
	v.SetDefault("APP_NAME", "User Auth Service")
	v.SetDefault("APP_ENV", "development")
	v.SetDefault("LOG_LEVEL", "debug")
	v.SetDefault("BASE_URL", "http://localhost:8080")
}
func (c *Config) GetDatabaseDSN() string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s", c.Database.Host, c.Database.Port, c.Database.User, c.Database.Password, c.Database.DBName, c.Database.SSLMode)
}

func (c *Config) IsProd() bool {
	return c.App.Environment == "production"
}
