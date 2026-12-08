package advisor

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

type Provider struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	DefaultProtocol string `json:"defaultProtocol"`
	BaseURL         string `json:"baseUrl"`
	DefaultModel    string `json:"defaultModel"`
	KeyOptional     bool   `json:"keyOptional"`
	IsLocal         bool   `json:"isLocal"`
}

var Providers = []Provider{
	{ID: "deepseek", Name: "DeepSeek", DefaultProtocol: ProtocolOpenAIResponses, BaseURL: "https://api.deepseek.com", DefaultModel: "deepseek-flash"},
	{ID: "qwen", Name: "通义千问", DefaultProtocol: ProtocolOpenAIChat, BaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1", DefaultModel: "qwen-plus"},
	{ID: "moonshot", Name: "Kimi", DefaultProtocol: ProtocolOpenAIChat, BaseURL: "https://api.moonshot.cn/v1", DefaultModel: "moonshot-v1-8k"},
	{ID: "zhipu", Name: "智谱", DefaultProtocol: ProtocolOpenAIChat, BaseURL: "https://open.bigmodel.cn/api/paas/v4", DefaultModel: "glm-4-flash"},
	{ID: "openai", Name: "OpenAI", DefaultProtocol: ProtocolOpenAIResponses, BaseURL: "https://api.openai.com/v1", DefaultModel: "gpt-4o-mini"},
	{ID: "ollama", Name: "Ollama（本地）", DefaultProtocol: ProtocolOpenAIChat, BaseURL: "http://localhost:11434/v1", DefaultModel: "qwen2.5:14b", KeyOptional: true, IsLocal: true},
	{ID: "lmstudio", Name: "LM Studio（本地）", DefaultProtocol: ProtocolOpenAIChat, BaseURL: "http://localhost:1234/v1", DefaultModel: "local-model", KeyOptional: true, IsLocal: true},
	{ID: "vllm", Name: "vLLM（本地/局域网）", DefaultProtocol: ProtocolOpenAIChat, BaseURL: "http://localhost:8000/v1", KeyOptional: true, IsLocal: true},
	{ID: "llamacpp", Name: "llama.cpp（本地）", DefaultProtocol: ProtocolOpenAIChat, BaseURL: "http://localhost:8080/v1", KeyOptional: true, IsLocal: true},
	{ID: "custom", Name: "自定义", DefaultProtocol: ProtocolOpenAIChat, KeyOptional: true},
}

type Settings struct {
	Provider           string `json:"provider"`
	Protocol           string `json:"protocol"`
	BaseURL            string `json:"baseUrl"`
	Model              string `json:"model"`
	NoKey              bool   `json:"noKey,omitempty"`
	TimeoutSeconds     int    `json:"timeoutSeconds,omitempty"`
	MaxContextChars    int    `json:"maxContextChars,omitempty"`
	InsecureSkipVerify bool   `json:"insecureSkipVerify,omitempty"`
	APIKey             string `json:"-"`
}
type storedSettings struct {
	Settings
	EncryptedKey string `json:"encryptedKey"`
}

func (s Settings) RequiresAPIKey() bool {
	if s.NoKey || s.APIKey != "" {
		return false
	}
	for _, p := range Providers {
		if p.ID == s.Provider && p.KeyOptional {
			return false
		}
	}
	return !isLoopbackURL(s.BaseURL)
}
func (s Settings) Configured() bool { return s.BaseURL != "" && s.Model != "" && !s.RequiresAPIKey() }
func (s Settings) EffectiveResultLimit() int {
	if s.MaxContextChars > 0 {
		return s.MaxContextChars
	}
	for _, p := range Providers {
		if p.ID == s.Provider && p.IsLocal {
			return 4000
		}
	}
	return 8000
}

func (s Settings) IsLocal() bool {
	for _, p := range Providers {
		if p.ID == s.Provider && p.IsLocal {
			return true
		}
	}
	return isLoopbackURL(s.BaseURL)
}
func isLoopbackURL(raw string) bool {
	u, e := url.Parse(raw)
	if e != nil {
		return false
	}
	h := strings.Trim(u.Hostname(), "[]")
	return h == "localhost" || h == "127.0.0.1" || h == "::1"
}

var ErrNoProtection = errors.New("secure key storage is only available on Windows")

func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "Pare", "advisor.json"), nil
}
func Load(path string) (Settings, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		p := Providers[0]
		return Settings{Provider: p.ID, Protocol: p.DefaultProtocol, BaseURL: p.BaseURL, Model: p.DefaultModel}, nil
	}
	if err != nil {
		return Settings{}, err
	}
	var stored storedSettings
	if err := json.Unmarshal(data, &stored); err != nil {
		return Settings{}, fmt.Errorf("parse %s: %w", path, err)
	}
	s := stored.Settings
	if s.Provider == "" {
		s.Provider = "custom"
	}
	if s.Protocol == "" {
		s.Protocol = ProtocolOpenAIChat
	}
	if stored.EncryptedKey != "" {
		sealed, e := base64.StdEncoding.DecodeString(stored.EncryptedKey)
		if e != nil {
			return s, fmt.Errorf("decode API key: %w", e)
		}
		key, e := unprotect(sealed)
		if e != nil {
			return s, fmt.Errorf("decrypt API key (saved by another Windows user?): %w", e)
		}
		s.APIKey = string(key)
	}
	return s, nil
}
func Save(path string, s Settings) error {
	stored := storedSettings{Settings: s}
	if s.APIKey != "" {
		sealed, e := protect([]byte(s.APIKey))
		if e != nil {
			return e
		}
		stored.EncryptedKey = base64.StdEncoding.EncodeToString(sealed)
	}
	data, e := json.MarshalIndent(stored, "", "  ")
	if e != nil {
		return e
	}
	if e = os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return e
	}
	tmp := path + ".tmp"
	if e = os.WriteFile(tmp, data, 0600); e != nil {
		return e
	}
	return os.Rename(tmp, path)
}
