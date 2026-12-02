package config

import (
	"fmt"
	"os"
	"sync"

	"gopkg.in/yaml.v3"
)

// Config 全局配置
type Config struct {
	mu sync.RWMutex

	Target    TargetConfig    `yaml:"target"`
	Auth      AuthConfig      `yaml:"auth"`
	Scan      ScanConfig      `yaml:"scan"`
	Report    ReportConfig    `yaml:"report"`
	Tools     ToolsConfig     `yaml:"tools"`
	Payloads  PayloadConfig   `yaml:"payloads"`
}

// TargetConfig 目标配置
type TargetConfig struct {
	BaseURL      string            `yaml:"base_url"`
	FrontendURL  string            `yaml:"frontend_url"`
	APIPrefix    string            `yaml:"api_prefix"`
	ExcludePaths []string          `yaml:"exclude_paths"`
	Headers      map[string]string `yaml:"headers"`
}

// AuthConfig 认证配置
type AuthConfig struct {
	Type               string            `yaml:"type"`
	JWTToken           string            `yaml:"jwt_token"`
	APIKey             string            `yaml:"api_key"`
	Username           string            `yaml:"username"`
	Password           string            `yaml:"password"`
	GithubClientID     string            `yaml:"github_client_id"`
	GithubClientSecret string            `yaml:"github_client_secret"`
	Cookies            map[string]string `yaml:"cookies"`
}

// ScanConfig 扫描配置
type ScanConfig struct {
	Threads        int               `yaml:"threads"`
	Timeout        int               `yaml:"timeout"`
	MaxDepth       int               `yaml:"max_depth"`
	RateLimit      int               `yaml:"rate_limit"`
	FollowRedirect bool              `yaml:"follow_redirect"`
	EnableModules  map[string]bool   `yaml:"enable_modules"`
}

// ReportConfig 报告配置
type ReportConfig struct {
	OutputDir string   `yaml:"output_dir"`
	Formats   []string `yaml:"formats"`
}

// ToolsConfig 外部工具配置
type ToolsConfig struct {
	NucleiPath    string `yaml:"nuclei_path"`
	SQLMapPath    string `yaml:"sqlmap_path"`
	NmapPath      string `yaml:"nmap_path"`
}

// PayloadConfig Payload 配置
type PayloadConfig struct {
	SQLInjection []string `yaml:"sql_injection"`
	XSS          []string `yaml:"xss"`
	XXE          []string `yaml:"xxe"`
	SSRF         []string `yaml:"ssrf"`
	LFI          []string `yaml:"lfi"`
	Command      []string `yaml:"command"`
}

var (
	instance *Config
	once     sync.Once
)

// GetConfig 获取全局配置单例
func GetConfig() *Config {
	once.Do(func() {
		instance = &Config{
			Target: TargetConfig{
				BaseURL:      "http://localhost:58306",
				FrontendURL:  "http://localhost:58307",
				APIPrefix:    "/api",
				ExcludePaths: []string{},
				Headers:      make(map[string]string),
			},
			Auth: AuthConfig{
				Type:               "jwt",
				JWTToken:           "",
				APIKey:             "",
				Username:           "",
				Password:           "",
				GithubClientID:     "",
				GithubClientSecret: "",
				Cookies:            make(map[string]string),
			},
			Scan: ScanConfig{
				Threads:        10,
				Timeout:        30,
				MaxDepth:       3,
				RateLimit:      100,
				FollowRedirect: true,
				EnableModules: map[string]bool{
					"sql_injection": true,
					"xss":           true,
					"authz":         true,
					"api":           true,
					"nuclei":        true,
				},
			},
			Report: ReportConfig{
				OutputDir: "reports",
				Formats:   []string{"html", "markdown", "json"},
			},
			Tools: ToolsConfig{
				NucleiPath: "nuclei",
				SQLMapPath: "sqlmap",
				NmapPath:   "nmap",
			},
			Payloads: PayloadConfig{
				SQLInjection: []string{},
				XSS:          []string{},
				XXE:          []string{},
				SSRF:         []string{},
				LFI:          []string{},
				Command:      []string{},
			},
		}
	})
	return instance
}

// LoadFromFile 从文件加载配置
func (c *Config) LoadFromFile(path string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("读取配置文件失败: %w", err)
	}

	if err := yaml.Unmarshal(data, c); err != nil {
		return fmt.Errorf("解析配置文件失败: %w", err)
	}

	return nil
}

// SaveToFile 保存配置到文件
func (c *Config) SaveToFile(path string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("序列化配置失败: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("写入配置文件失败: %w", err)
	}

	return nil
}

// GetTargetURL 获取目标 URL
func (c *Config) GetTargetURL() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Target.BaseURL
}

// SetTargetURL 设置目标 URL
func (c *Config) SetTargetURL(url string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Target.BaseURL = url
}

// SetAuthToken 设置认证令牌
func (c *Config) SetAuthToken(token string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Auth.JWTToken = token
}

// GetFullAPIPath 获取完整 API 路径
func (c *Config) GetFullAPIPath(path string) string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	baseURL := c.Target.BaseURL
	apiPrefix := c.Target.APIPrefix
	return baseURL + apiPrefix + path
}

// IsModuleEnabled 检查模块是否启用
func (c *Config) IsModuleEnabled(module string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if enabled, ok := c.Scan.EnableModules[module]; ok {
		return enabled
	}
	return false
}

// Validate 验证配置是否有效
func (c *Config) Validate() error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.Target.BaseURL == "" {
		return fmt.Errorf("目标 URL 不能为空")
	}

	if c.Scan.Threads < 1 {
		return fmt.Errorf("线程数必须大于 0")
	}

	if c.Scan.Timeout < 1 {
		return fmt.Errorf("超时时间必须大于 0")
	}

	if c.Scan.RateLimit < 1 {
		return fmt.Errorf("速率限制必须大于 0")
	}

	return nil
}

// IsValid 验证配置是否有效 (兼容旧接口)
func (c *Config) IsValid() error {
	return c.Validate()
}
