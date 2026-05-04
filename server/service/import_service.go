package service

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"zest-server/dto"
	"zest-server/model"
)

type ImportResult struct {
	Created []model.TestCase `json:"cases"`
	Skipped int              `json:"skipped"`
}

type ImportService struct {
	CaseSvc *CaseService
}

func NewImportService(caseSvc *CaseService) *ImportService {
	return &ImportService{CaseSvc: caseSvc}
}

func ParseOnly(format, content, baseURL string) ([]dto.CreateCaseReq, error) {
	switch format {
	case "swagger":
		return parseSwagger(content, baseURL)
	case "postman":
		return parsePostman(content, baseURL)
	case "url_list":
		return parseURLList(content, baseURL)
	default:
		return nil, fmt.Errorf("unsupported format: %s", format)
	}
}

func (s *ImportService) Import(format, content, baseURL string, userID uint) (*ImportResult, error) {
	reqs, err := ParseOnly(format, content, baseURL)
	if err != nil {
		return nil, err
	}

	result := &ImportResult{}
	for _, req := range reqs {
		if req.BaseURL == "" {
			req.BaseURL = "http://localhost"
		}
		tc, err := s.CaseSvc.Create(&req, userID)
		if err != nil {
			result.Skipped++
			continue
		}
		result.Created = append(result.Created, *tc)
	}
	return result, nil
}

// ── Swagger/OpenAPI ──

func parseSwagger(content, defaultBaseURL string) ([]dto.CreateCaseReq, error) {
	var doc map[string]interface{}
	if err := json.Unmarshal([]byte(content), &doc); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}

	var reqs []dto.CreateCaseReq
	baseURL := defaultBaseURL

	// OpenAPI 3.x: servers[0].url
	if servers, ok := doc["servers"].([]interface{}); ok && len(servers) > 0 {
		if srv, ok := servers[0].(map[string]interface{}); ok {
			if u, ok := srv["url"].(string); ok && baseURL == "" {
				baseURL = u
			}
		}
	}
	// Swagger 2.0: host + basePath
	if baseURL == "" {
		if host, _ := doc["host"].(string); host != "" {
			baseURL = host
			if base, _ := doc["basePath"].(string); base != "" {
				baseURL += base
			}
		}
	}
	if !strings.HasPrefix(baseURL, "http") {
		baseURL = "http://" + baseURL
	}

	paths, _ := doc["paths"].(map[string]interface{})
	if paths == nil {
		return nil, fmt.Errorf("no paths found in swagger document")
	}

	for path, methods := range paths {
		methodsMap, ok := methods.(map[string]interface{})
		if !ok {
			continue
		}
		for method, details := range methodsMap {
			method = strings.ToUpper(method)
			if !isHTTPMethod(method) {
				continue
			}
			detail, _ := details.(map[string]interface{})

			name := ""
			sum, _ := detail["summary"].(string)
			opID, _ := detail["operationId"].(string)
			if sum != "" {
				name = sum
			} else if opID != "" {
				name = opID
			} else {
				name = fmt.Sprintf("%s %s", method, path)
			}

			caseKey := ""
			if opID != "" {
				caseKey = opID
			} else {
				caseKey = sanitizeKey(method + " " + path)
			}

			req := dto.CreateCaseReq{
				CaseKey:       caseKey,
				Name:          name,
				BaseURL:       baseURL,
				Method:        method,
				Path:          path,
				ValidateRules: defaultValidate(),
			}

			// Parameters → variables / headers / path replacement
			params := extractParams(detail)
			req.Variables = model.JSONMap{}
			for _, p := range params {
				if p["in"] == "header" {
					if req.Headers == nil {
						req.Headers = model.JSONMap{}
					}
					req.Headers[p["name"]] = "${" + p["name"] + "}"
				}
				if p["in"] == "query" || p["in"] == "path" {
					req.Variables[p["name"]] = ""
				}
			}

		// Request body (OpenAPI 3.x)
		if body, ok := detail["requestBody"].(map[string]interface{}); ok {
			req.Body = extractSchema(body)
		}

		reqs = append(reqs, req)
		}
	}
	return reqs, nil
}

// ── Postman Collection v2.1 ──

func parsePostman(content, defaultBaseURL string) ([]dto.CreateCaseReq, error) {
	var doc map[string]interface{}
	if err := json.Unmarshal([]byte(content), &doc); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}

	var reqs []dto.CreateCaseReq
	baseURL := defaultBaseURL

	// Try to get host from collection variables
	if v, ok := doc["variable"].([]interface{}); ok {
		for _, iv := range v {
			if vm, ok := iv.(map[string]interface{}); ok {
				if k, _ := vm["key"].(string); k == "baseUrl" || k == "base_url" {
					if u, _ := vm["value"].(string); u != "" && baseURL == "" {
						baseURL = u
					}
				}
			}
		}
	}

	walkPostmanItems(doc["item"], baseURL, &reqs, "", "")
	return reqs, nil
}

func walkPostmanItems(raw interface{}, baseURL string, reqs *[]dto.CreateCaseReq, parentName, parentID string) {
	switch items := raw.(type) {
	case []interface{}:
		for _, item := range items {
			walkPostmanItems(item, baseURL, reqs, parentName, parentID)
		}
	case map[string]interface{}:
		// Check if it's a folder (has item array)
		if subItems, ok := items["item"]; ok {
			folderName, _ := items["name"].(string)
			folderID, _ := items["id"].(string)
			walkPostmanItems(subItems, baseURL, reqs, folderName, folderID)
			return
		}
		// It's a request
		req, ok := items["request"].(map[string]interface{})
		if !ok {
			return
		}
		method, _ := req["method"].(string)
		if method == "" {
			return
		}

		// Extract URL
		urlObj, _ := req["url"].(map[string]interface{})
		var path string
		if rawURL, _ := urlObj["raw"].(string); rawURL != "" {
			// Strip base_url prefix
			path = extractPath(rawURL, baseURL)
		} else if host, _ := urlObj["host"].([]interface{}); host != nil {
			pathArr := []string{}
			for _, h := range host {
				pathArr = append(pathArr, fmt.Sprint(h))
			}
			if p, _ := urlObj["path"].([]interface{}); p != nil {
				for _, pp := range p {
					pathArr = append(pathArr, fmt.Sprint(pp))
				}
			}
			path = "/" + strings.Join(pathArr, "/")
		}

		// Extract headers
		headers := model.JSONMap{}
		if hdrs, ok := req["header"].([]interface{}); ok {
			for _, h := range hdrs {
				if hm, ok := h.(map[string]interface{}); ok {
					k, _ := hm["key"].(string)
					v, _ := hm["value"].(string)
					if k != "" && v != "" {
						headers[k] = v
					}
				}
			}
		}

		// Extract body
		body := model.JSONMap{}
		if b, ok := req["body"].(map[string]interface{}); ok {
			if raw, _ := b["raw"].(string); raw != "" {
				json.Unmarshal([]byte(raw), &body)
			}
		}

		name, _ := items["name"].(string)
		if name == "" {
			name = fmt.Sprintf("%s %s", method, path)
		}
		if parentName != "" {
			name = parentName + " - " + name
		}

		caseKey := sanitizeKey(name)
		if caseKey == "" {
			caseKey = sanitizeKey(method + " " + path)
		}

		*reqs = append(*reqs, dto.CreateCaseReq{
			CaseKey:       caseKey,
			Name:          name,
			BaseURL:       baseURL,
			Method:        method,
			Path:          path,
			Headers:       headers,
			Body:          body,
			ValidateRules: defaultValidate(),
		})
	}
}

// ── URL List ──

var urlLineRe = regexp.MustCompile(`(?i)^\s*(GET|POST|PUT|DELETE|PATCH|HEAD|OPTIONS)\s+(\S+)(?:\s+(.*))?$`)

func parseURLList(content, baseURL string) ([]dto.CreateCaseReq, error) {
	var reqs []dto.CreateCaseReq
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}
		matches := urlLineRe.FindStringSubmatch(line)
		if matches == nil {
			continue
		}
		method := strings.ToUpper(matches[1])
		path := matches[2]
		body := model.JSONMap{}
		if matches[3] != "" {
			json.Unmarshal([]byte(matches[3]), &body)
		}
		caseKey := sanitizeKey(method + " " + path)
		name := fmt.Sprintf("%s %s", method, path)

		reqs = append(reqs, dto.CreateCaseReq{
			CaseKey:       caseKey,
			Name:          name,
			BaseURL:       baseURL,
			Method:        method,
			Path:          path,
			Body:          body,
			ValidateRules: defaultValidate(),
		})
		_ = i
	}
	if len(reqs) == 0 {
		return nil, fmt.Errorf("no valid lines found. Format: GET /path or POST /path {\"key\":\"val\"}")
	}
	return reqs, nil
}

// ── Helpers ──

func defaultValidate() model.JSONArray {
	return model.JSONArray{
		map[string]interface{}{"equals": []interface{}{"status_code", float64(200)}},
	}
}

func isHTTPMethod(m string) bool {
	switch strings.ToUpper(m) {
	case "GET", "POST", "PUT", "DELETE", "PATCH", "HEAD", "OPTIONS":
		return true
	}
	return false
}

func sanitizeKey(s string) string {
	s = strings.ToLower(s)
	re := regexp.MustCompile(`[/{}\s]+`)
	s = re.ReplaceAllString(s, "_")
	re2 := regexp.MustCompile(`_+`)
	s = re2.ReplaceAllString(s, "_")
	s = strings.Trim(s, "_")
	return s
}

func extractPath(rawURL, baseURL string) string {
	// Try to extract path from full URL
	if baseURL != "" {
		rawURL = strings.TrimPrefix(rawURL, baseURL)
	}
	// Remove protocol if present
	rawURL = regexp.MustCompile(`^https?://[^/]+`).ReplaceAllString(rawURL, "")
	if rawURL == "" {
		rawURL = "/"
	}
	return rawURL
}

func extractParams(detail map[string]interface{}) []map[string]string {
	var out []map[string]string
	extract := func(paramsList interface{}) {
		params, ok := paramsList.([]interface{})
		if !ok {
			return
		}
		for _, p := range params {
			pm, ok := p.(map[string]interface{})
			if !ok {
				continue
			}
			entry := map[string]string{}
			if n, _ := pm["name"].(string); n != "" {
				entry["name"] = n
			}
			if in, _ := pm["in"].(string); in != "" {
				entry["in"] = in
			}
		// OpenAPI 3.x: schema → example
		// Swagger 2.0: body → schema
		if _, hasSchema := pm["schema"]; hasSchema || entry["in"] == "body" {
			entry["in"] = "body"
		}
		out = append(out, entry)
		}
	}
	extract(detail["parameters"])
	// OpenAPI 3.x: parameters from path level (inherited by all methods)
	return out
}

func extractSchema(body map[string]interface{}) model.JSONMap {
	// Try OpenAPI 3.x: requestBody → content → application/json → schema
	content, ok := body["content"].(map[string]interface{})
	if !ok {
		return nil
	}
	jsonContent, ok := content["application/json"].(map[string]interface{})
	if !ok {
		return nil
	}
	schema, ok := jsonContent["schema"].(map[string]interface{})
	if !ok {
		return nil
	}
	result := schemaToJSON(schema)
	if m, ok := result.(map[string]interface{}); ok {
		return model.JSONMap(m)
	}
	return nil
}

func schemaToJSON(schema map[string]interface{}) interface{} {
	t, _ := schema["type"].(string)
	switch t {
	case "object":
		out := map[string]interface{}{}
		if props, ok := schema["properties"].(map[string]interface{}); ok {
			for k, v := range props {
				if vm, ok := v.(map[string]interface{}); ok {
					out[k] = schemaToJSON(vm)
				}
			}
		}
		return out
	case "array":
		if items, ok := schema["items"].(map[string]interface{}); ok {
			return []interface{}{schemaToJSON(items)}
		}
		return []interface{}{}
	case "string":
		if ex, ok := schema["example"]; ok {
			return ex
		}
		return ""
	case "integer", "number":
		if ex, ok := schema["example"]; ok {
			return ex
		}
		return 0
	case "boolean":
		return false
	default:
		return nil
	}
}
