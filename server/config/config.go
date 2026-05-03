package config

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	RabbitMQ RabbitMQConfig
	JWT      JWTConfig
}

type ServerConfig struct {
	Port string
	Mode string // debug / release
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	Charset  string
}

func (d DatabaseConfig) DSN() string {
	return d.User + ":" + d.Password + "@tcp(" + d.Host + ":" + d.Port + ")/" + d.DBName + "?charset=" + d.Charset + "&parseTime=True&loc=Local"
}

type RabbitMQConfig struct {
	URL         string
	Exchange    string
	ResultQueue string
}

type JWTConfig struct {
	Secret      string
	ExpireHours int
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{Port: "9090", Mode: "debug"},
		Database: DatabaseConfig{
			Host: "localhost", Port: "3306", User: "root",
			Password: "www.184WYOP.com", DBName: "zest_platform", Charset: "utf8mb4",
		},
		RabbitMQ: RabbitMQConfig{
			URL:      "amqp://Kanon:231310627@localhost:5672",
			Exchange: "test_jobs", ResultQueue: "test_results",
		},
		JWT: JWTConfig{Secret: "change-me-in-production", ExpireHours: 24},
	}
}
