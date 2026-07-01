package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// Config 应用主配置
type Config struct {
	Server        ServerConfig `toml:"server"`
	CheckInterval int          `toml:"check_interval"` // 检查间隔（秒）
	MaxFetch      int          `toml:"max_fetch"`      // 每次最多获取新邮件数
	Rules         []Rule       `toml:"rules"`
	Notify        NotifyConfig `toml:"notify"`
}

// ServerConfig IMAP 服务器配置
type ServerConfig struct {
	Host     string `toml:"host"`
	Port     int    `toml:"port"`
	Username string `toml:"username"`
	Password string `toml:"password"`
	UseTLS   bool   `toml:"use_tls"`
}

// Rule 邮件匹配规则
type Rule struct {
	Name    string `toml:"name"`
	Sender  string `toml:"sender"`  // 发件人子串匹配（大小写不敏感）
	Subject string `toml:"subject"` // 标题子串匹配（大小写不敏感）
	Regex   string `toml:"regex"`   // 正则表达式匹配标题
}

// NotifyConfig 通知配置
type NotifyConfig struct {
	Enabled     bool `toml:"enabled"`
	MaxPerCycle int  `toml:"max_per_cycle"` // 每次检查最多发送通知数
}

// LoadConfig 从指定路径加载配置文件，并应用默认值
func LoadConfig(path string) (*Config, error) {
	cfg := &Config{
		CheckInterval: 300,
		MaxFetch:      50,
		Notify: NotifyConfig{
			Enabled:     true,
			MaxPerCycle: 5,
		},
	}
	cfg.Server.Port = 993
	cfg.Server.UseTLS = true

	if _, err := toml.DecodeFile(path, cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// validate 校验必填字段
func (c *Config) validate() error {
	if c.Server.Host == "" {
		return fmt.Errorf("配置错误: server.host 不能为空")
	}
	if c.Server.Username == "" {
		return fmt.Errorf("配置错误: server.username 不能为空")
	}
	if c.Server.Password == "" {
		return fmt.Errorf("配置错误: server.password 不能为空")
	}
	if c.CheckInterval < 30 {
		c.CheckInterval = 30
	}
	if c.MaxFetch < 1 {
		c.MaxFetch = 50
	}
	if c.Notify.MaxPerCycle < 1 {
		c.Notify.MaxPerCycle = 5
	}
	return nil
}

// ConfigDir 返回配置目录路径
func ConfigDir() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "."
	}
	return filepath.Join(dir, "mailbar")
}

// StatePath 返回状态文件路径
func StatePath() string {
	return filepath.Join(ConfigDir(), "state")
}
