package bastion

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func testRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	Register(r)
	return r
}

func do(r *gin.Engine, method, path, body, cookie string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func login(t *testing.T, r *gin.Engine) string {
	t.Helper()
	w := do(r, http.MethodPost, "/api/bastion/login", `{"username":"admin","password":"admin"}`, "")
	if w.Code != http.StatusOK {
		t.Fatalf("login status=%d body=%s", w.Code, w.Body.String())
	}
	var data map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &data); err != nil {
		t.Fatal(err)
	}
	if data["needTotp"] != false || data["token"] == "" {
		t.Fatalf("login contract mismatch: %v", data)
	}
	sc := w.Header().Get("Set-Cookie")
	if !strings.Contains(sc, sessionCookieName) {
		t.Fatalf("missing session cookie: %q", sc)
	}
	return strings.Split(sc, ";")[0]
}

func TestLoginContract(t *testing.T) {
	r := testRouter()
	login(t, r)
	// 错误凭据：HTTP 400 + {message,code}，业务码取参照 zh-CN.json
	w := do(r, http.MethodPost, "/api/bastion/login", `{"username":"admin","password":"wrong"}`, "")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("bad credential status=%d", w.Code)
	}
	var e map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &e)
	if e["code"] != float64(10004) || e["message"] != "账号或密码不正确" {
		t.Fatalf("error envelope mismatch: %v", e)
	}
}

func TestUnauthenticatedRejected(t *testing.T) {
	r := testRouter()
	w := do(r, http.MethodGet, "/api/bastion/admin/assets", "", "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
}

func TestResourceCRUDParity(t *testing.T) {
	r := testRouter()
	ck := login(t, r)
	// create：Api<T>.create 返回实体对象
	w := do(r, http.MethodPost, "/api/bastion/admin/assets", `{"name":"host-01","protocol":"ssh"}`, ck)
	if w.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", w.Code, w.Body.String())
	}
	var created map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &created)
	id, _ := created["id"].(string)
	if id == "" || created["name"] != "host-01" {
		t.Fatalf("create shape mismatch: %v", created)
	}
	// getAll：裸数组
	w = do(r, http.MethodGet, "/api/bastion/admin/assets", "", ck)
	var list []map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &list)
	if len(list) != 1 || list[0]["id"] != id {
		t.Fatalf("getAll mismatch: %s", w.Body.String())
	}
	// getPaging：PageData{items,total}
	w = do(r, http.MethodGet, "/api/bastion/admin/assets/paging?page=1&size=10", "", ck)
	var page map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &page)
	if page["total"] != float64(1) || page["items"] == nil {
		t.Fatalf("paging mismatch: %v", page)
	}
	// getById
	w = do(r, http.MethodGet, "/api/bastion/admin/assets/"+id, "", ck)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "host-01") {
		t.Fatalf("getById mismatch: %d %s", w.Code, w.Body.String())
	}
	// updateById / deleteById → 204（v3 parseResponse 返回 undefined）
	w = do(r, http.MethodPut, "/api/bastion/admin/assets/"+id, `{"name":"host-02"}`, ck)
	if w.Code != http.StatusNoContent {
		t.Fatalf("put status=%d", w.Code)
	}
	w = do(r, http.MethodDelete, "/api/bastion/admin/assets/"+id, "", ck)
	if w.Code != http.StatusNoContent {
		t.Fatalf("delete status=%d", w.Code)
	}
	w = do(r, http.MethodGet, "/api/bastion/admin/assets/"+id, "", ck)
	if w.Code != http.StatusNotFound {
		t.Fatalf("deleted entity should 404, got %d", w.Code)
	}
}

func TestSpecialEndpointsParity(t *testing.T) {
	r := testRouter()
	ck := login(t, r)
	cases := []struct {
		path     string
		contains string
	}{
		{"/api/bastion/account/info", `"menus"`},
		{"/api/bastion/admin/menus", `"dashboard"`},
		{"/api/bastion/branding", `"Next Terminal"`},
		{"/api/bastion/license", `"free"`},
		{"/api/bastion/login-status", `"Logged In"`},
		{"/api/bastion/properties", `"systemName"`},
		{"/api/bastion/swagger/doc.json", `"openapi"`},
	}
	for _, tc := range cases {
		w := do(r, http.MethodGet, tc.path, "", ck)
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), tc.contains) {
			t.Errorf("%s: status=%d body=%s", tc.path, w.Code, w.Body.String())
		}
	}
}

// TestEndpointCoverage 是技能阶段 3 的「线路形状测试」：
// 参照前端的每条端点形状都必须能被本通道分发命中（不出现契约 404）。
func TestEndpointCoverage(t *testing.T) {
	buildIndex()
	r := testRouter()
	ck := login(t, r)
	paramRe := regexp.MustCompile(`:p[0-9]+`)
	missed := 0
	for _, s := range EndpointSpecs {
		path := paramRe.ReplaceAllString("/api/bastion"+s.Path, "probe")
		w := do(r, s.Method, path, "{}", ck)
		// 404 + 40400 表示契约外未分发；404 + 10000 是「记录不存在」，属正常业务响应。
		if w.Code == http.StatusNotFound && strings.Contains(w.Body.String(), "40400") {
			t.Errorf("endpoint shape not served: %s %s", s.Method, s.Path)
			missed++
		}
	}
	if missed > 0 {
		t.Fatalf("%d endpoint shapes not covered", missed)
	}
}

func TestErrorCodesFromReference(t *testing.T) {
	for code, want := range map[int]string{
		1000:  "令牌无效。",
		1004:  "", // 占位：不存在于参照表，跳过
		10004: "账号或密码不正确",
		10010: "登录来源 IP 不在允许范围内",
		20000: "无法获取许可证信息。",
		60001: "密码长度未达到当前策略的最低要求。",
	} {
		if want == "" {
			continue
		}
		if got := ErrorMessages[code]; got != want {
			t.Errorf("error %d: got %q want %q", code, got, want)
		}
	}
	if len(ErrorMessages) < 50 {
		t.Fatalf("error code table incomplete: %d", len(ErrorMessages))
	}
}

// TestFirstScreenResponseShapes 是 2026-12-06 线上 /bastion 白屏缺陷的回归测试。
// 根因：/admin/dashboard/* 三个端点返回同一个对象，而 DashboardPage.tsx 把
// asset-types / date-counter 当数组用（.map、<AreaChart data=>），抛 TypeError 白屏。
// 判据来自 dashboard-api.ts 的 TypeScript 标注与页面的实际用法，不是猜的。
func TestFirstScreenResponseShapes(t *testing.T) {
	r := testRouter()
	ck := login(t, r)

	cases := []struct {
		path  string
		shape string // "array" / "object" / "paged" / "image"
	}{
		{"/admin/dashboard/asset-types", "array"},
		{"/admin/dashboard/v2/date-counter", "array"},
		{"/admin/dashboard/time-counter", "object"},
		{"/admin/monitoring/global-status", "object"},
		{"/admin/menus", "array"},
		{"/account/info", "object"},
		{"/properties", "object"},
		{"/branding", "object"},
		{"/license", "object"},
		{"/admin/license", "object"},
		{"/admin/sessions/paging?pageIndex=1&pageSize=5&status=disconnected", "paged"},
	}
	for _, tc := range cases {
		w := do(r, http.MethodGet, "/api/bastion"+tc.path, "", ck)
		if w.Code != http.StatusOK {
			t.Errorf("%s: status=%d body=%s", tc.path, w.Code, w.Body.String())
			continue
		}
		var v any
		if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
			t.Errorf("%s: invalid JSON %v", tc.path, err)
			continue
		}
		got := "scalar"
		switch v.(type) {
		case []any:
			got = "array"
		case map[string]any:
			// PageData<T> 的形状是 {items, total}；只看 items 会把监控概览里
			// 的 items 数组误判成分页对象（参照 v3.10.3 的 global-status 即如此）。
			m := v.(map[string]any)
			_, hasItems := m["items"]
			_, hasTotal := m["total"]
			if hasItems && hasTotal {
				got = "paged"
			} else {
				got = "object"
			}
		}
		if got != tc.shape {
			t.Errorf("%s: shape=%s want %s (body=%s)", tc.path, got, tc.shape, w.Body.String()[:min(120, len(w.Body.String()))])
		}
	}

	// /logo 必须是合法图片且无需会话（favicon 与登录页 <img> 会请求它）
	w := do(r, http.MethodGet, "/api/bastion/logo", "", "")
	if w.Code != http.StatusOK || !strings.HasPrefix(w.Header().Get("Content-Type"), "image/") {
		t.Errorf("/logo: status=%d content-type=%q", w.Code, w.Header().Get("Content-Type"))
	}
	if strings.HasPrefix(strings.TrimSpace(w.Body.String()), "[") {
		t.Errorf("/logo returned an array instead of an image: %s", w.Body.String()[:min(80, len(w.Body.String()))])
	}
}

// TestShapeTableCoversDashboard 保证形状表本身没被后续重生成漏掉关键项。
func TestShapeTableCoversDashboard(t *testing.T) {
	for key, want := range map[string]string{
		"GET /admin/dashboard/asset-types":     "array",
		"GET /admin/dashboard/v2/date-counter": "array",
		"GET /admin/dashboard/time-counter":    "object",
		"GET /admin/license":                   "object",
	} {
		if got := responseShapes[key]; got != want {
			t.Errorf("responseShapes[%q]=%q want %q", key, got, want)
		}
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// TestResourceGroupPagingParity 是 2026-12-06 第二次线上白屏的回归测试（C010）。
// 根因：前端 sessionApi 的 group 是 "admin/sessions"（多段），真实请求
// /admin/sessions/paging?...；后端 handleResource 早期只认 1/2 段，落空后 stub
// 返回 []，DashboardPage.tsx:297 的 sessionQuery.data?.items.map(...) 抛 TypeError。
// 而首轮自测误打 /sessions/paging（单段），从未覆盖真实路径。
func TestResourceGroupPagingParity(t *testing.T) {
	r := testRouter()
	ck := login(t, r)
	if len(resourceGroups) < 30 {
		t.Fatalf("resourceGroups too small: %d", len(resourceGroups))
	}
	multi := 0
	for group := range resourceGroups {
		if strings.Contains(group, "/") {
			multi++
		}
		w := do(r, http.MethodGet,
			"/api/bastion/"+group+"/paging?pageIndex=1&pageSize=5&status=disconnected", "", ck)
		if w.Code != http.StatusOK {
			t.Errorf("%s/paging: status=%d body=%s", group, w.Code, w.Body.String()[:min(120, len(w.Body.String()))])
			continue
		}
		var page map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &page); err != nil {
			t.Errorf("%s/paging: invalid JSON %v", group, err)
			continue
		}
		if items, ok := page["items"].([]any); !ok || items == nil {
			t.Errorf("%s/paging: missing items array: %s", group, w.Body.String()[:min(120, len(w.Body.String()))])
		}
		if _, ok := page["total"]; !ok {
			t.Errorf("%s/paging: missing total: %s", group, w.Body.String()[:min(120, len(w.Body.String()))])
		}
	}
	if multi < 30 {
		t.Errorf("expected majority of groups to be multi-segment, got %d", multi)
	}

	// 浏览器登录后 DashboardPage 的真实首屏请求，逐字对齐。
	w := do(r, http.MethodGet,
		"/api/bastion/admin/sessions/paging?pageIndex=1&pageSize=5&status=disconnected", "", ck)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"items"`) {
		t.Fatalf("dashboard session paging broken: %d %s", w.Code, w.Body.String())
	}
}
