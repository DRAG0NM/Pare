package advisor

import (
	"fmt"
	"net/url"
	"strings"
)

const (
	ProtocolOpenAIChat      = "openai-chat"
	ProtocolOpenAIResponses = "openai-responses"
	ProtocolAnthropic       = "anthropic"
)

func ResolveEndpoint(baseURL, protocol string) (string, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	u, err := url.Parse(baseURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("接口地址必须以 http:// 或 https:// 开头")
	}
	switch protocol {
	case "", ProtocolOpenAIChat:
		if strings.HasSuffix(baseURL, "/chat/completions") {
			return baseURL, nil
		}
		return baseURL + "/chat/completions", nil
	case ProtocolOpenAIResponses:
		if strings.HasSuffix(baseURL, "/responses") {
			return baseURL, nil
		}
		return baseURL + "/responses", nil
	case ProtocolAnthropic:
		if strings.HasSuffix(baseURL, "/messages") {
			return baseURL, nil
		}
		if strings.HasSuffix(baseURL, "/v1") {
			return baseURL + "/messages", nil
		}
		return baseURL + "/v1/messages", nil
	default:
		return "", fmt.Errorf("不支持的接口协议：%s", protocol)
	}
}
