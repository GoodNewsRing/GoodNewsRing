package detector

import (
	"strings"

	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/config"
	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/scanner"
	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/utils"
)

func newConfiguredHTTPClient(target string, options *scanner.ScanOptions) *utils.HTTPClient {
	client := utils.NewHTTPClient(target, options.Timeout)
	if options.SkipTLSVerify {
		client.SetInsecureSkipVerify(true)
	}
	if options.AuthToken != "" {
		client.SetJWTToken(options.AuthToken)
	}
	if options.APIToken != "" {
		client.SetAPIKey(options.APIToken)
	}
	for key, value := range options.Headers {
		client.SetHeader(key, value)
	}
	for key, value := range options.Cookies {
		client.SetCookie(key, value)
	}
	return client
}

func normalizeCategory(category string) string {
	c := strings.TrimSpace(strings.ToLower(category))
	switch c {
	case "", "all":
		return "all"
	case "jwt", "jwt_protected", "jwt-protected":
		return "jwt"
	case "api_token", "api-token", "api_token_protected", "api-token-protected":
		return "api_token"
	case "admin":
		return "admin"
	case "public":
		return "public"
	case "protected":
		return "protected"
	default:
		return c
	}
}

func selectEndpointsByCategory(catalog *config.APICatalog, category string) []config.Endpoint {
	switch normalizeCategory(category) {
	case "all":
		return catalog.GetAllEndpoints()
	case "public":
		return catalog.GetPublicEndpoints()
	case "jwt":
		return catalog.GetEndpointsByCategory("jwt_protected")
	case "api_token":
		return catalog.GetEndpointsByCategory("api_token_protected")
	case "admin":
		return catalog.GetEndpointsByCategory("admin")
	case "protected":
		var endpoints []config.Endpoint
		endpoints = appendUniqueEndpoints(endpoints, catalog.GetEndpointsByCategory("jwt_protected"))
		endpoints = appendUniqueEndpoints(endpoints, catalog.GetEndpointsByCategory("api_token_protected"))
		endpoints = appendUniqueEndpoints(endpoints, catalog.GetEndpointsByCategory("admin"))
		return endpoints
	default:
		if _, ok := catalog.Categories[category]; ok {
			return catalog.GetEndpointsByCategory(category)
		}
		return catalog.GetAllEndpoints()
	}
}

func applyEndpointSelection(catalog *config.APICatalog, options *scanner.ScanOptions) []config.Endpoint {
	if options == nil {
		return catalog.GetAllEndpoints()
	}
	endpoints := selectEndpointsByCategory(catalog, options.Category)
	return filterEndpointsByDiscovery(endpoints, options.DiscoveredEndpoints)
}

func applyPublicEndpointSelection(catalog *config.APICatalog, options *scanner.ScanOptions) []config.Endpoint {
	if options == nil {
		return catalog.GetPublicEndpoints()
	}
	switch normalizeCategory(options.Category) {
	case "all", "public":
		return filterEndpointsByDiscovery(catalog.GetPublicEndpoints(), options.DiscoveredEndpoints)
	default:
		return []config.Endpoint{}
	}
}

func applyProtectedEndpointSelection(catalog *config.APICatalog, options *scanner.ScanOptions) []config.Endpoint {
	if options == nil {
		return catalog.GetProtectedEndpoints()
	}
	switch normalizeCategory(options.Category) {
	case "all", "protected":
		return filterEndpointsByDiscovery(catalog.GetProtectedEndpoints(), options.DiscoveredEndpoints)
	case "public":
		return []config.Endpoint{}
	case "jwt":
		return filterEndpointsByDiscovery(catalog.GetEndpointsByCategory("jwt_protected"), options.DiscoveredEndpoints)
	case "api_token":
		return filterEndpointsByDiscovery(catalog.GetEndpointsByCategory("api_token_protected"), options.DiscoveredEndpoints)
	case "admin":
		return filterEndpointsByDiscovery(catalog.GetEndpointsByCategory("admin"), options.DiscoveredEndpoints)
	default:
		endpoints := selectEndpointsByCategory(catalog, options.Category)
		return filterEndpointsByDiscovery(endpoints, options.DiscoveredEndpoints)
	}
}

func applyAdminEndpointSelection(catalog *config.APICatalog, options *scanner.ScanOptions) []config.Endpoint {
	if options == nil {
		return catalog.GetEndpointsByCategory("admin")
	}
	switch normalizeCategory(options.Category) {
	case "all", "protected", "admin":
		return filterEndpointsByDiscovery(catalog.GetEndpointsByCategory("admin"), options.DiscoveredEndpoints)
	default:
		return []config.Endpoint{}
	}
}

func filterEndpointsByDiscovery(endpoints []config.Endpoint, discovered map[string]bool) []config.Endpoint {
	if len(discovered) == 0 {
		return endpoints
	}

	filtered := make([]config.Endpoint, 0, len(endpoints))
	for _, endpoint := range endpoints {
		if discovered[endpointKey(endpoint.Method, endpoint.Path)] {
			filtered = append(filtered, endpoint)
		}
	}
	return filtered
}

func endpointKey(method, path string) string {
	return strings.ToUpper(method) + " " + path
}

func appendUniqueEndpoints(dst []config.Endpoint, src []config.Endpoint) []config.Endpoint {
	existing := make(map[string]bool, len(dst))
	for _, endpoint := range dst {
		existing[endpointKey(endpoint.Method, endpoint.Path)] = true
	}
	for _, endpoint := range src {
		key := endpointKey(endpoint.Method, endpoint.Path)
		if existing[key] {
			continue
		}
		existing[key] = true
		dst = append(dst, endpoint)
	}
	return dst
}
