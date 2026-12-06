package bastion

import (
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// Register 挂 /api/bastion 独立通道。
//
// 为什么用单一 catch-all 而不是 Gin 参数路由：参照前端有 245 条路径形态，
// 同一层级既存在静态段（/login）又存在通配段（/:group），Gin 的路由树对此会 panic。
// 自分发把形状匹配收进本包，既避免冲突，也让「端点是否存在」可由契约表直接验收。
func Register(r *gin.Engine) {
	r.Any("/api/bastion", Dispatch)
	r.Any("/api/bastion/*path", Dispatch)
}

var (
	staticOnce bool
	staticIdx  = map[string]EndpointSpec{}
	paramIdx   []compiledSpec
)

type compiledSpec struct {
	spec  EndpointSpec
	parts []string
}

func buildIndex() {
	if staticOnce {
		return
	}
	staticOnce = true
	for _, s := range EndpointSpecs {
		parts := strings.Split(strings.Trim(s.Path, "/"), "/")
		hasParam := false
		for _, p := range parts {
			if strings.HasPrefix(p, ":") {
				hasParam = true
				break
			}
		}
		if !hasParam {
			staticIdx[s.Method+" "+s.Path] = s
		} else {
			paramIdx = append(paramIdx, compiledSpec{spec: s, parts: parts})
		}
	}
	// 具体度优先：段数多、静态段多的排前面
	sort.SliceStable(paramIdx, func(i, j int) bool {
		a, b := paramIdx[i].parts, paramIdx[j].parts
		if len(a) != len(b) {
			return len(a) > len(b)
		}
		return countStatic(a) > countStatic(b)
	})
}

func countStatic(parts []string) int {
	n := 0
	for _, p := range parts {
		if !strings.HasPrefix(p, ":") {
			n++
		}
	}
	return n
}

func normalize(raw string) ([]string, string) {
	p := strings.TrimRight(raw, "/")
	segs := make([]string, 0)
	for _, s := range strings.Split(strings.Trim(p, "/"), "/") {
		if s != "" {
			segs = append(segs, s)
		}
	}
	return segs, "/" + strings.Join(segs, "/")
}

// Dispatch 全部参照端点的统一入口。
func Dispatch(c *gin.Context) {
	buildIndex()
	method := c.Request.Method
	segs, path := normalize(c.Param("path"))
	key := method + " " + path

	if method == http.MethodOptions || method == http.MethodHead {
		c.Status(http.StatusNoContent)
		return
	}
	// ① 会话校验必须早于任何数据端点。参照实现所有非认证端点都要求会话，
	//    若放在特化端点之后，/account/info 等会在未登录时被读取（对标自测试 P-02 发现）。
	if !isPublic(method, path) && !sessionOK(c) {
		fail(c, http.StatusUnauthorized, 1000, "")
		return
	}
	// ② 特化端点（登录、账号、菜单、仪表盘、设置等真实语义）
	if h, found := specialHandlers[key]; found {
		h(c)
		return
	}
	// ②'' 会话详情：/portal/sessions/:id 需要按真实会话数据返回 ExportSession，
	//     否则 declaredShapes 的空对象会让终端页拿不到 protocol/assetName。
	if method == http.MethodGet && strings.HasPrefix(path, "/portal/sessions/") &&
		!strings.HasSuffix(path, "/share") && !strings.Contains(strings.TrimPrefix(path, "/portal/sessions/"), "/") {
		handleGetSessionByPath(c)
		return
	}
	// ②' 强制形状端点：契约表里被通用 CRUD 层误吞的静态路径（如 /admin/license 曾返回
	//     「请求的记录不存在」404 并触发全局错误提示）。仅登记人工核对过的项。
	if sh, found := forcedShapes[key]; found {
		shapeResponse(c, sh)
		return
	}
	// ②'' 前端声明过的静态 GET 端点：契约生成器把 ${this.group} 视作单段变量，
	// 而真实 group 常含斜杠（/admin/assets/tags 是 3 段），此前线上会落到 40400。
	// 这里按前端 TypeScript 标注的形状精确接管，避免整批页面报「端点未注册」。
	if sh, found := declaredShapes[key]; found {
		shapeResponse(c, sh)
		return
	}
	// WebSocket 终端通道：/access/terminal 接真实 SSH 网关；图形通道
	// （/access/graphics，依赖 guacd）仍是真实缺口，显式 501 不伪装成功。
	if strings.EqualFold(c.GetHeader("Upgrade"), "websocket") {
		if method == http.MethodGet && path == "/access/terminal" {
			handleTerminalWS(c)
			return
		}
		fail(c, http.StatusNotImplemented, 10017, "")
		return
	}
	// ③ 契约表里的完全静态端点
	if spec, found := staticIdx[key]; found {
		stub(c, spec, segs)
		return
	}
	// ④ 通用资源 CRUD（Api<T> 基类 6 个标准方法，真实持久化）。
	//    静态 GET 形状端点不得被 POST 当成 create，否则会写入 id="groups" 这类脏实体
	//    （2026-12-06 线上 asset 表实测：该行缺 protocol，导致列表渲染白屏）。
	if method == http.MethodPost {
		if _, isStaticShape := declaredShapes["GET "+path]; isStaticShape {
			fail(c, http.StatusMethodNotAllowed, 40400, "静态端点不接受创建请求")
			return
		}
	}
	if handleResource(c, method, segs) {
		return
	}
	// ⑤ 其余动作/查询端点按形状匹配，返回契约一致的数据形状
	if spec := matchSpec(method, segs); spec != nil {
		stub(c, *spec, segs)
		return
	}
	// 契约外请求与「记录不存在」必须可区分：前者用 40400，后者用参照业务码 10000。
	fail(c, http.StatusNotFound, 40400, "端点未在参照契约中注册")
}

func matchSpec(method string, segs []string) *EndpointSpec {
	for _, cs := range paramIdx {
		if cs.spec.Method != method || len(cs.parts) != len(segs) {
			continue
		}
		matched := true
		for i, p := range cs.parts {
			if strings.HasPrefix(p, ":") {
				continue
			}
			if p != segs[i] {
				matched = false
				break
			}
		}
		if matched {
			s := cs.spec
			return &s
		}
	}
	return nil
}

// handleResource 覆盖参照 Api<T> 基类的标准 CRUD 语义。
// group 一律以 resourceGroups（由参照前端 super(group) 声明生成）整体匹配，
// 支持任意段数：参照前端 36 个资源组里 35 个是多段（admin/sessions 等），
// 早期按「1 段=集合 / 2 段=单体」猜测段数会让 /admin/sessions/paging 落空，
// 被形状 stub 返回 []，页面 sessionQuery.data?.items.map(...) 即崩溃（C010）。
func handleResource(c *gin.Context, method string, segs []string) bool {
	if len(segs) == 0 {
		return false
	}
	// ① 集合路径 /<group>：getAll / create
	if group := strings.Join(segs, "/"); resourceGroups[group] {
		switch method {
		case http.MethodGet:
			ok(c, listEntities(group))
			return true
		case http.MethodPost:
			b := body(c)
			id, _ := b["id"].(string)
			if id == "" {
				id = randomToken(12)
			}
			created(c, upsertEntity(group, id, b))
			return true
		}
		return false
	}
	// ② 单体路径 /<group>/<id|paging>：getPaging / getById / updateById / deleteById
	if len(segs) < 2 {
		return false
	}
	group := strings.Join(segs[:len(segs)-1], "/")
	id := segs[len(segs)-1]
	if !resourceGroups[group] {
		return false
	}
	if id == "paging" && method == http.MethodGet {
		// 参照 Api.getPaging 用 pageIndex/pageSize；同时兼容底座旧参数 page/size。
		page, _ := strconv.Atoi(c.DefaultQuery("pageIndex", c.DefaultQuery("page", "1")))
		size, _ := strconv.Atoi(c.DefaultQuery("pageSize", c.DefaultQuery("size", "10")))
		if page < 1 {
			page = 1
		}
		if size < 1 {
			size = 10
		}
		q := map[string]string{
			"keyword": c.Query("keyword"), "name": c.Query("name"),
			"protocol": c.Query("protocol"), "type": c.Query("type"),
			"status": c.Query("status"),
		}
		items, total := pagingEntities(group, page, size, q)
		ok(c, gin.H{"items": items, "total": total})
		return true
	}
	switch method {
	case http.MethodGet:
		if v, found := getEntity(group, id); found {
			ok(c, v)
		} else {
			fail(c, http.StatusNotFound, 10000, "")
		}
		return true
	case http.MethodPut, http.MethodPatch:
		b := body(c)
		// 编辑表单读到的是脱敏占位符，不能把它回写成真实凭据。
		for k, v := range b {
			if isMaskPlaceholder(v) && sensitiveKeys[k] {
				delete(b, k)
			}
		}
		if cur, found := getEntity(group, id); found {
			for k, v := range cur {
				if _, exists := b[k]; !exists {
					b[k] = v
				}
			}
		}
		upsertEntity(group, id, b)
		noContent(c)
		return true
	case http.MethodDelete:
		deleteEntity(group, id)
		noContent(c)
		return true
	}
	return false
}

// shapeResponse 按前端 TypeScript 声明的形状返回默认数据。
// 表由 scripts/bastion-gen-shapes.py 从参照前端 API 客户端标注生成，是唯一权威；
// 下方关键词启发式仅作为表未覆盖时的兜底。
func shapeResponse(c *gin.Context, shape string) {
	switch shape {
	case "array":
		ok(c, []any{})
	case "paged":
		ok(c, gin.H{"items": []any{}, "total": 0})
	case "scalar":
		ok(c, "")
	case "null":
		ok(c, nil)
	default:
		ok(c, gin.H{})
	}
}

// stub 为动作/查询端点返回与参照契约一致的默认形状。
func stub(c *gin.Context, spec EndpointSpec, segs []string) {
	switch spec.Method {
	case http.MethodDelete, http.MethodPut, http.MethodPatch:
		noContent(c)
		return
	case http.MethodPost:
		ok(c, gin.H{"ok": true})
		return
	}
	// ① 前端类型标注生成的形状表（权威）
	if sh, found := responseShapes[spec.Method+" "+spec.Path]; found {
		shapeResponse(c, sh)
		return
	}
	path := spec.Path
	if strings.Contains(path, "paging") || strings.HasSuffix(path, "/logs") {
		ok(c, gin.H{"items": []any{}, "total": 0})
		return
	}
	last := ""
	if len(segs) > 0 {
		last = segs[len(segs)-1]
	}
	objectWords := []string{"stats", "counter", "config", "settings", "preferences", "policy",
		"status", "info", "metrics", "overview", "summary", "tree", "license", "branding",
		"detail", "stat", "support-types", "properties", "consent", "version", "options",
		"password-policy", "db-proxy-info", "machine-id", "scopes", "get-register-param"}
	for _, w := range objectWords {
		if strings.Contains(path, w) || last == w {
			ok(c, gin.H{})
			return
		}
	}
	ok(c, []any{})
}
