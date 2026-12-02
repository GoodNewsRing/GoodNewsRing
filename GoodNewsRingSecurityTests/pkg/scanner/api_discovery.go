// GoodNewsRingSecurityTests/pkg/scanner/api_discovery.go
package scanner

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/config"
	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/utils"
)

// APIDiscovery API 发现工具
type APIDiscovery struct {
	client  *utils.HTTPClient
	catalog *config.APICatalog
}

// NewAPIDiscovery 创建 API 发现工具
func NewAPIDiscovery(baseURL string) *APIDiscovery {
	return &APIDiscovery{
		client:  utils.NewHTTPClient(baseURL, 30),
		catalog: config.GetDefaultAPICatalog(),
	}
}

// SetAuthToken 设置认证 Token
func (d *APIDiscovery) SetAuthToken(token string) {
	if token != "" {
		d.client.SetJWTToken(token)
	}
}

// DiscoverAllEndpoints 发现所有端点
func (d *APIDiscovery) DiscoverAllEndpoints() (*EndpointDiscoveryResult, error) {
	result := &EndpointDiscoveryResult{
		TotalEndpoints:       len(d.catalog.GetAllEndpoints()),
		PublicEndpoints:      []config.Endpoint{},
		ProtectedEndpoints:   []config.Endpoint{},
		AdminEndpoints:       []config.Endpoint{},
		UnreachableEndpoints: []config.Endpoint{},
	}

	for _, endpoint := range d.catalog.GetPublicEndpoints() {
		if d.isEndpointReachable(endpoint) {
			result.PublicEndpoints = append(result.PublicEndpoints, endpoint)
		} else {
			result.UnreachableEndpoints = append(result.UnreachableEndpoints, endpoint)
		}
	}

	for _, endpoint := range d.catalog.GetProtectedEndpoints() {
		if d.isEndpointReachable(endpoint) {
			result.ProtectedEndpoints = append(result.ProtectedEndpoints, endpoint)
		} else {
			result.UnreachableEndpoints = append(result.UnreachableEndpoints, endpoint)
		}
	}

	return result, nil
}

// isEndpointReachable 检查端点是否可达
func (d *APIDiscovery) isEndpointReachable(endpoint config.Endpoint) bool {
	var resp *utils.HTTPResponse
	var err error

	// 使用默认路径参数值
	path := endpoint.Path
	for _, param := range endpoint.Parameters {
		if param.Type == "path" {
			defaultValue := "1"
			if param.DataType == "string" {
				defaultValue = "test"
			}
			path = strings.Replace(path, ":"+param.Name, defaultValue, -1)
		}
	}

	switch endpoint.Method {
	case "GET":
		resp, err = d.client.Get(path, nil)
	case "POST":
		resp, err = d.client.Post(path, []byte("{}"))
	case "PUT":
		resp, err = d.client.Put(path, []byte("{}"))
	case "DELETE":
		resp, err = d.client.Delete(path)
	default:
		return false
	}

	if err != nil {
		return false
	}

	// 只要不是 404 就认为端点存在
	return resp.StatusCode != http.StatusNotFound
}

// GetEndpointStats 获取端点统计
func (d *APIDiscovery) GetEndpointStats() map[string]int {
	stats := make(map[string]int)

	for categoryName, category := range d.catalog.Categories {
		count := len(category.Endpoints)
		for _, sub := range category.Subcategories {
			count += len(sub.Endpoints)
		}
		stats[categoryName] = count
	}

	return stats
}

// ExportToJSON 导出端点信息到 JSON
func (d *APIDiscovery) ExportToJSON() (string, error) {
	data := map[string]interface{}{
		"version":   d.catalog.Version,
		"base_url":  d.catalog.BaseURL,
		"endpoints": d.catalog.GetAllEndpoints(),
	}

	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return "", err
	}

	return string(jsonData), nil
}

// EndpointDiscoveryResult 端点发现结果
type EndpointDiscoveryResult struct {
	TotalEndpoints       int               `json:"total_endpoints"`
	PublicEndpoints      []config.Endpoint `json:"public_endpoints"`
	ProtectedEndpoints   []config.Endpoint `json:"protected_endpoints"`
	AdminEndpoints       []config.Endpoint `json:"admin_endpoints"`
	UnreachableEndpoints []config.Endpoint `json:"unreachable_endpoints"`
}

// PrintSummary 打印摘要
func (r *EndpointDiscoveryResult) PrintSummary() {
	fmt.Printf("API 端点发现摘要:\n")
	fmt.Printf("  总端点数: %d\n", r.TotalEndpoints)
	fmt.Printf("  公开端点: %d\n", len(r.PublicEndpoints))
	fmt.Printf("  认证端点: %d\n", len(r.ProtectedEndpoints))
	fmt.Printf("  管理员端点: %d\n", len(r.AdminEndpoints))
	fmt.Printf("  不可达端点: %d\n", len(r.UnreachableEndpoints))
}
