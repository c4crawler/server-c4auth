package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const validConfig = `logging:
  level: debug
  format: text

grpc:
  port: 30002

http:
  port: 30003

postgresql:
  host: 127.0.0.1
  port: 5432
  db: c4auth
  username: pg-user
  password: pg-pass

redis:
  addrs:
    - 127.0.0.1:6379
  db: 0
  password: redis-pass
  master_name:
  sentinel_password:
`

func writeConfig(t *testing.T, dir, env, content string) {
	t.Helper()
	path := filepath.Join(dir, env+".yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
}

func TestLoadForEnvSuccess(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, dir, "dev", validConfig)
	cfg, err := LoadForEnv("dev", dir)
	if err != nil {
		t.Fatalf("LoadForEnv() error = %v", err)
	}
	if cfg.Logging.Level != "debug" || cfg.Logging.Format != "text" {
		t.Fatalf("logging = %+v", cfg.Logging)
	}
	if cfg.GRPC.Port != 30002 {
		t.Fatalf("grpc port = %d", cfg.GRPC.Port)
	}
	if cfg.HTTP.Port != 30003 {
		t.Fatalf("http port = %d", cfg.HTTP.Port)
	}
	if cfg.PostgreSQL.Host != "127.0.0.1" || cfg.PostgreSQL.Port != 5432 {
		t.Fatalf("postgresql = %+v", cfg.PostgreSQL)
	}
	if len(cfg.Redis.Addrs) != 1 || cfg.Redis.Addrs[0] != "127.0.0.1:6379" {
		t.Fatalf("redis addrs = %v", cfg.Redis.Addrs)
	}
}

func TestLoadForEnvMissingFile(t *testing.T) {
	if _, err := LoadForEnv("dev", t.TempDir()); err == nil {
		t.Fatal("LoadForEnv() expected error for missing file")
	}
}

func TestLoadForEnvInvalidYAML(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, dir, "dev", "logging: [")
	if _, err := LoadForEnv("dev", dir); err == nil {
		t.Fatal("LoadForEnv() expected error for invalid yaml")
	}
}

func TestLoadForEnvMissingCriticalConfig(t *testing.T) {
	dir := t.TempDir()
	bad := strings.Replace(validConfig, "  port: 30002\n", "", 1)
	writeConfig(t, dir, "dev", bad)
	if _, err := LoadForEnv("dev", dir); err == nil {
		t.Fatal("LoadForEnv() expected error for missing grpc port")
	}
}

func TestLoadForEnvMissingHTTPPort(t *testing.T) {
	dir := t.TempDir()
	bad := strings.Replace(validConfig, "http:\n  port: 30003\n", "", 1)
	writeConfig(t, dir, "dev", bad)
	if _, err := LoadForEnv("dev", dir); err == nil {
		t.Fatal("LoadForEnv() expected error for missing http port")
	}
}

func TestLoadForEnvInvalidHTTPPort(t *testing.T) {
	dir := t.TempDir()
	bad := strings.Replace(validConfig, "  port: 30003\n", "  port: 70000\n", 1)
	writeConfig(t, dir, "dev", bad)
	if _, err := LoadForEnv("dev", dir); err == nil {
		t.Fatal("LoadForEnv() expected error for invalid http port")
	}
}

func TestLoadForEnvInvalidRedisAddrs(t *testing.T) {
	dir := t.TempDir()
	bad := strings.Replace(validConfig, "  addrs:\n    - 127.0.0.1:6379\n", "  addrs: []\n", 1)
	writeConfig(t, dir, "dev", bad)
	if _, err := LoadForEnv("dev", dir); err == nil {
		t.Fatal("LoadForEnv() expected error for empty redis addrs")
	}
}

func TestLoadEnvEmpty(t *testing.T) {
	t.Setenv("ENV", "")
	if _, err := Load(); err == nil {
		t.Fatal("Load() expected error for empty ENV")
	}
	t.Setenv("ENV", "   ")
	if _, err := Load(); err == nil {
		t.Fatal("Load() expected error for blank ENV")
	}
}

func TestLoadForEnvEmptyEnv(t *testing.T) {
	if _, err := LoadForEnv("", t.TempDir()); err == nil {
		t.Fatal("LoadForEnv() expected error for empty env")
	}
}

func TestLoadDevConfig(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	dir := filepath.Join(filepath.Dir(file), "..", "..", "..", "configs")
	cfg, err := LoadForEnv("dev", dir)
	if err != nil {
		t.Fatalf("LoadForEnv(dev) error = %v", err)
	}
	if cfg.Logging.Level == "" || cfg.Logging.Format == "" {
		t.Fatalf("logging = %+v", cfg.Logging)
	}
	if cfg.GRPC.Port <= 0 {
		t.Fatalf("grpc port = %d", cfg.GRPC.Port)
	}
	if cfg.HTTP.Port <= 0 {
		t.Fatalf("http port = %d", cfg.HTTP.Port)
	}
	if cfg.PostgreSQL.Host == "" || cfg.PostgreSQL.DB == "" {
		t.Fatalf("postgresql = %+v", cfg.PostgreSQL)
	}
	if len(cfg.Redis.Addrs) == 0 {
		t.Fatalf("redis addrs = %v", cfg.Redis.Addrs)
	}
}

func TestValidateNil(t *testing.T) {
	if err := Validate(nil); err == nil {
		t.Fatal("Validate(nil) expected error")
	}
}

func TestValidateInvalidFields(t *testing.T) {
	cfg := &Config{
		Logging: LoggingConfig{Level: "verbose", Format: "text"},
		GRPC:    GRPCConfig{Port: 30002},
		HTTP:    HTTPConfig{Port: 30003},
		PostgreSQL: PostgreSQLConfig{
			Host: "127.0.0.1", Port: 5432, DB: "c4auth", Username: "u", Password: "p",
		},
		Redis: RedisConfig{Addrs: []string{"127.0.0.1:6379"}},
	}
	if err := Validate(cfg); err == nil {
		t.Fatal("Validate() expected error for invalid logging level")
	}
	cfg.Logging.Level = "info"
	cfg.GRPC.Port = 70000
	if err := Validate(cfg); err == nil {
		t.Fatal("Validate() expected error for invalid grpc port")
	}
	cfg.GRPC.Port = 30002
	cfg.HTTP.Port = 0
	if err := Validate(cfg); err == nil {
		t.Fatal("Validate() expected error for invalid http port")
	}
}
