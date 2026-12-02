package utils

import (
	"bytes"
	"crypto/tls"
	"io"
	"net/http"
	"net/url"
	"time"
)

// HTTPResponse HTTP 响应封装
type HTTPResponse struct {
	StatusCode  int
	Headers     http.Header
	Body        []byte
	URL         string
	Duration    time.Duration
	RequestBody string
}

// GetBodyString 获取响应体字符串
func (r *HTTPResponse) GetBodyString() string {
	return string(r.Body)
}

// HTTPClient HTTP 客户端
type HTTPClient struct {
	BaseURL     string
	Client      *http.Client
	Headers     map[string]string
	Cookies     map[string]string
	JWTToken    string
	APIKey      string
	Timeout     time.Duration
}

// NewHTTPClient 创建 HTTP 客户端
func NewHTTPClient(baseURL string, timeout time.Duration) *HTTPClient {
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	return &HTTPClient{
		BaseURL: baseURL,
		Client: &http.Client{
			Timeout: timeout,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{
					InsecureSkipVerify: false,
				},
			},
		},
		Headers: make(map[string]string),
		Cookies: make(map[string]string),
		Timeout: timeout,
	}
}

// SetHeader 设置请求头
func (c *HTTPClient) SetHeader(key, value string) {
	c.Headers[key] = value
}

// SetCookie 设置 Cookie
func (c *HTTPClient) SetCookie(name, value string) {
	c.Cookies[name] = value
}

// SetJWTToken 设置 JWT Token
func (c *HTTPClient) SetJWTToken(token string) {
	c.JWTToken = token
}

// SetAPIKey 设置 API Key
func (c *HTTPClient) SetAPIKey(key string) {
	c.APIKey = key
}

// SetInsecureSkipVerify 设置是否跳过 TLS 证书校验
func (c *HTTPClient) SetInsecureSkipVerify(skip bool) {
	transport, ok := c.Client.Transport.(*http.Transport)
	if !ok {
		return
	}
	if transport.TLSClientConfig == nil {
		transport.TLSClientConfig = &tls.Config{}
	}
	transport.TLSClientConfig.InsecureSkipVerify = skip
}

// Get 发送 GET 请求
func (c *HTTPClient) Get(path string, params map[string]string) (*HTTPResponse, error) {
	fullURL := c.buildURL(path)

	if len(params) > 0 {
		query := url.Values{}
		for k, v := range params {
			query.Set(k, v)
		}
		fullURL = fullURL + "?" + query.Encode()
	}

	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, err
	}

	return c.doRequest(req)
}

// Post 发送 POST 请求
func (c *HTTPClient) Post(path string, body []byte) (*HTTPResponse, error) {
	fullURL := c.buildURL(path)

	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}

	req, err := http.NewRequest("POST", fullURL, bodyReader)
	if err != nil {
		return nil, err
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	return c.doRequest(req)
}

// Put 发送 PUT 请求
func (c *HTTPClient) Put(path string, body []byte) (*HTTPResponse, error) {
	fullURL := c.buildURL(path)

	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}

	req, err := http.NewRequest("PUT", fullURL, bodyReader)
	if err != nil {
		return nil, err
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	return c.doRequest(req)
}

// Delete 发送 DELETE 请求
func (c *HTTPClient) Delete(path string) (*HTTPResponse, error) {
	fullURL := c.buildURL(path)
	req, err := http.NewRequest("DELETE", fullURL, nil)
	if err != nil {
		return nil, err
	}

	return c.doRequest(req)
}

// buildURL 构建完整 URL
func (c *HTTPClient) buildURL(path string) string {
	if len(path) > 0 && path[0] == '/' {
		return c.BaseURL + path
	}
	return c.BaseURL + "/" + path
}

// doRequest 执行请求
func (c *HTTPClient) doRequest(req *http.Request) (*HTTPResponse, error) {
	// 设置默认请求头
	req.Header.Set("User-Agent", "GoodNewsRing-Security-Scanner/1.0")

	// 应用自定义请求头
	for key, value := range c.Headers {
		req.Header.Set(key, value)
	}

	// 设置认证信息
	if c.JWTToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.JWTToken)
	}
	if c.APIKey != "" {
		req.Header.Set("X-API-Key", c.APIKey)
	}

	// 设置 Cookie
	if len(c.Cookies) > 0 {
		for name, value := range c.Cookies {
			req.AddCookie(&http.Cookie{Name: name, Value: value})
		}
	}

	// 执行请求
	start := time.Now()
	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// 读取响应体
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	duration := time.Since(start)

	return &HTTPResponse{
		StatusCode: resp.StatusCode,
		Headers:    resp.Header,
		Body:       body,
		URL:        req.URL.String(),
		Duration:   duration,
	}, nil
}

// IsSuccess 检查是否为成功响应
func (r *HTTPResponse) IsSuccess() bool {
	return r.StatusCode >= 200 && r.StatusCode < 300
}

// IsClientError 检查是否为客户端错误
func (r *HTTPResponse) IsClientError() bool {
	return r.StatusCode >= 400 && r.StatusCode < 500
}

// IsServerError 检查是否为服务器错误
func (r *HTTPResponse) IsServerError() bool {
	return r.StatusCode >= 500 && r.StatusCode < 600
}
