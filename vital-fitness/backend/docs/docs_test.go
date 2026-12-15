package docs_test

import (
	"encoding/json"
	"strings"
	"testing"

	"vital-fitness/backend/internal/config"
	"vital-fitness/backend/internal/router"

	"github.com/gin-gonic/gin"
	"github.com/swaggo/swag"
)

func ginPathToSwaggerPath(ginPath string) string {
	trimmed := strings.TrimPrefix(ginPath, "/api/v1")
	parts := strings.Split(trimmed, "/")
	for i, p := range parts {
		if strings.HasPrefix(p, ":") {
			parts[i] = "{" + strings.TrimPrefix(p, ":") + "}"
		}
	}
	return strings.Join(parts, "/")
}

func TestSwaggerSpecInSyncWithRouter(t *testing.T) {
	raw, err := swag.ReadDoc()
	if err != nil {
		t.Fatalf("swag.ReadDoc() failed: %v", err)
	}

	var spec struct {
		Swagger  string                                `json:"swagger"`
		BasePath string                                `json:"basePath"`
		Paths    map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal([]byte(raw), &spec); err != nil {
		t.Fatalf("swagger.json is not valid JSON: %v", err)
	}
	if spec.Swagger != "2.0" {
		t.Fatalf("expected swagger 2.0, got %q", spec.Swagger)
	}
	if spec.BasePath != "/api/v1" {
		t.Fatalf("expected basePath /api/v1, got %q", spec.BasePath)
	}

	// 验证所有已废弃的 /moods 路径已彻底移除
	for p := range spec.Paths {
		if strings.Contains(strings.ToLower(p), "mood") {
			t.Fatalf("deprecated mood path still exists in swagger.json: %s", p)
		}
	}

	gin.SetMode(gin.TestMode)
	r := router.SetupRouter("test", config.WeChat{}, config.DashScope{})
	for _, route := range r.Routes() {
		if !strings.HasPrefix(route.Path, "/api/v1/") {
			continue
		}
		if strings.Contains(strings.ToLower(route.Path), "mood") {
			t.Fatalf("deprecated mood route still registered in router: %s %s", route.Method, route.Path)
		}
		swPath := ginPathToSwaggerPath(route.Path)
		methods, ok := spec.Paths[swPath]
		if !ok {
			t.Errorf("route %s %s missing from swagger.json (expected path %q)", route.Method, route.Path, swPath)
			continue
		}
		if _, ok := methods[strings.ToLower(route.Method)]; !ok {
			t.Errorf("method %s for %s missing from swagger.json", route.Method, swPath)
		}
	}
}
