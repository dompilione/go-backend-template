package config

import (
	"os"
	"testing"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name        string
		envVars     map[string]string
		wantErr     bool
		validateFn  func(*testing.T, *Config)
		setup       func()
		teardown    func()
	}{
		{
			name: "successful load with all required env vars",
			envVars: map[string]string{
				"PORT":        "8080",
				"DATABASE_URL": "postgres://user:pass@localhost/dbname",
				"LOG_LEVEL":   "info",
			},
			wantErr: false,
			validateFn: func(t *testing.T, cfg *Config) {
				if cfg.Port != "8080" {
					t.Errorf("Port = %v, want 8080", cfg.Port)
				}
				if cfg.DatabaseURL != "postgres://user:pass@localhost/dbname" {
					t.Errorf("DatabaseURL = %v, want postgres://user:pass@localhost/dbname", cfg.DatabaseURL)
				}
				if cfg.LogLevel != "info" {
					t.Errorf("LogLevel = %v, want info", cfg.LogLevel)
				}
			},
			setup: func() {
				os.Setenv("PORT", "8080")
				os.Setenv("DATABASE_URL", "postgres://user:pass@localhost/dbname")
				os.Setenv("LOG_LEVEL", "info")
			},
			teardown: func() {
				os.Unsetenv("PORT")
				os.Unsetenv("DATABASE_URL")
				os.Unsetenv("LOG_LEVEL")
			},
		},
		{
			name: "fails when PORT is missing",
			envVars: map[string]string{
				"DATABASE_URL": "postgres://user:pass@localhost/dbname",
				"LOG_LEVEL":   "info",
			},
			wantErr: true,
			setup: func() {
				os.Unsetenv("PORT")
				os.Setenv("DATABASE_URL", "postgres://user:pass@localhost/dbname")
				os.Setenv("LOG_LEVEL", "info")
			},
			teardown: func() {
				os.Unsetenv("PORT")
				os.Unsetenv("DATABASE_URL")
				os.Unsetenv("LOG_LEVEL")
			},
		},
		{
			name: "fails when DATABASE_URL is missing",
			envVars: map[string]string{
				"PORT":      "8080",
				"LOG_LEVEL": "info",
			},
			wantErr: true,
			setup: func() {
				os.Setenv("PORT", "8080")
				os.Unsetenv("DATABASE_URL")
				os.Setenv("LOG_LEVEL", "info")
			},
			teardown: func() {
				os.Unsetenv("PORT")
				os.Unsetenv("DATABASE_URL")
				os.Unsetenv("LOG_LEVEL")
			},
		},
		{
			name: "fails when LOG_LEVEL is missing",
			envVars: map[string]string{
				"PORT":        "8080",
				"DATABASE_URL": "postgres://user:pass@localhost/dbname",
			},
			wantErr: true,
			setup: func() {
				os.Setenv("PORT", "8080")
				os.Setenv("DATABASE_URL", "postgres://user:pass@localhost/dbname")
				os.Unsetenv("LOG_LEVEL")
			},
			teardown: func() {
				os.Unsetenv("PORT")
				os.Unsetenv("DATABASE_URL")
				os.Unsetenv("LOG_LEVEL")
			},
		},
		{
			name: "accepts valid log levels",
			envVars: map[string]string{
				"PORT":        "8080",
				"DATABASE_URL": "postgres://user:pass@localhost/dbname",
				"LOG_LEVEL":   "debug",
			},
			wantErr: false,
			validateFn: func(t *testing.T, cfg *Config) {
				if cfg.LogLevel != "debug" {
					t.Errorf("LogLevel = %v, want debug", cfg.LogLevel)
				}
			},
			setup: func() {
				os.Setenv("PORT", "8080")
				os.Setenv("DATABASE_URL", "postgres://user:pass@localhost/dbname")
				os.Setenv("LOG_LEVEL", "debug")
			},
			teardown: func() {
				os.Unsetenv("PORT")
				os.Unsetenv("DATABASE_URL")
				os.Unsetenv("LOG_LEVEL")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setup != nil {
				tt.setup()
			}
			if tt.teardown != nil {
				defer tt.teardown()
			}

			cfg, err := Load()
			if (err != nil) != tt.wantErr {
				t.Errorf("Load() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && tt.validateFn != nil {
				tt.validateFn(t, cfg)
			}
		})
	}
}

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name: "valid config",
			config: &Config{
				Port:        "8080",
				DatabaseURL: "postgres://user:pass@localhost/dbname",
				LogLevel:    "info",
			},
			wantErr: false,
		},
		{
			name: "empty port",
			config: &Config{
				Port:        "",
				DatabaseURL: "postgres://user:pass@localhost/dbname",
				LogLevel:    "info",
			},
			wantErr: true,
		},
		{
			name: "empty database URL",
			config: &Config{
				Port:        "8080",
				DatabaseURL: "",
				LogLevel:    "info",
			},
			wantErr: true,
		},
		{
			name: "empty log level",
			config: &Config{
				Port:        "8080",
				DatabaseURL: "postgres://user:pass@localhost/dbname",
				LogLevel:    "",
			},
			wantErr: true,
		},
		{
			name: "invalid log level",
			config: &Config{
				Port:        "8080",
				DatabaseURL: "postgres://user:pass@localhost/dbname",
				LogLevel:    "invalid",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Config.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

