// Package config 提供配置结构定义、加载与校验。
package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/spf13/viper"
)

const DefaultConfigDir = "configs"

// Config 服务配置。
type Config struct {
	Logging    LoggingConfig    `mapstructure:"logging"`
	GRPC       GRPCConfig       `mapstructure:"grpc"`
	HTTP       HTTPConfig       `mapstructure:"http"`
	PostgreSQL PostgreSQLConfig `mapstructure:"postgresql"`
	Redis      RedisConfig      `mapstructure:"redis"`
}

// LoggingConfig 日志配置。
type LoggingConfig struct {
	Level  string `mapstructure:"level" validate:"required,oneof=debug info warn error"`
	Format string `mapstructure:"format" validate:"required,oneof=text json"`
}

// GRPCConfig gRPC 服务配置。
type GRPCConfig struct {
	Port int `mapstructure:"port" validate:"required,min=1,max=65535"`
}

// HTTPConfig HTTP 服务配置。
type HTTPConfig struct {
	Port int `mapstructure:"port" validate:"required,min=1,max=65535"`
}

// PostgreSQLConfig PostgreSQL 配置。
type PostgreSQLConfig struct {
	Host     string `mapstructure:"host" validate:"required"`
	Port     int    `mapstructure:"port" validate:"required,min=1,max=65535"`
	DB       string `mapstructure:"db" validate:"required"`
	Username string `mapstructure:"username" validate:"required"`
	Password string `mapstructure:"password" validate:"required"`
}

// RedisConfig Redis 配置。
type RedisConfig struct {
	Addrs            []string `mapstructure:"addrs" validate:"required,min=1,dive,required"`
	DB               int      `mapstructure:"db" validate:"min=0"`
	Password         string   `mapstructure:"password"`
	MasterName       string   `mapstructure:"master_name"`
	SentinelPassword string   `mapstructure:"sentinel_password"`
}

// Load 按环境变量 ENV 加载默认目录中的配置文件。
func Load() (*Config, error) {
	env := strings.TrimSpace(os.Getenv("ENV"))
	if env == "" {
		return nil, errors.New("环境变量 ENV 不能为空")
	}
	return LoadForEnv(env, DefaultConfigDir)
}

// LoadForEnv 加载指定环境、指定目录下的配置文件。
func LoadForEnv(env, dir string) (*Config, error) {
	if strings.TrimSpace(env) == "" {
		return nil, errors.New("环境名不能为空")
	}
	v := viper.New()
	v.SetConfigName(env)
	v.SetConfigType("yaml")
	v.AddConfigPath(dir)
	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("读取 %s 环境配置失败: %w", env, err)
	}
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("解析 %s 环境配置失败: %w", env, err)
	}
	if err := Validate(&cfg); err != nil {
		return nil, fmt.Errorf("校验 %s 环境配置失败: %w", env, err)
	}
	return &cfg, nil
}

// Validate 校验配置是否完整合法。
func Validate(cfg *Config) error {
	if cfg == nil {
		return errors.New("配置不能为空")
	}
	v := validator.New(validator.WithRequiredStructEnabled())
	if err := v.Struct(cfg); err != nil {
		return fmt.Errorf("配置字段不合法: %w", err)
	}
	return nil
}
