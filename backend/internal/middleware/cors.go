package middleware

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"

	"backend/internal/security"
)

type CORSMiddleware struct {
	trustedOrigins      map[string]bool
	allowPrivateNetwork bool
}

func NewCORSMiddleware(cfg *security.SecurityConfig) *CORSMiddleware {
	origins := make(map[string]bool)
	for _, o := range cfg.TrustedOrigins {
		trimmed := strings.TrimRight(strings.TrimSpace(o), "/")
		if trimmed != "" && trimmed != "*" {
			origins[trimmed] = true
		}
	}
	return &CORSMiddleware{
		trustedOrigins:      origins,
		allowPrivateNetwork: cfg.AllowPrivateNetwork,
	}
}

func (m *CORSMiddleware) isAllowedOrigin(origin string) bool {
	u, err := url.Parse(origin)
	if err != nil || u.User != nil || u.Hostname() == "" || origin != u.Scheme+"://"+u.Host {
		return false
	}
	switch u.Hostname() {
	case "127.0.0.1", "localhost", "::1":
		return u.Scheme == "http" || u.Scheme == "https"
	}
	return u.Scheme == "https" && m.trustedOrigins[origin]
}

func isLocalOrigin(origin string) bool {
	u, err := url.Parse(origin)
	return err == nil && (u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost" || u.Hostname() == "::1")
}

func (m *CORSMiddleware) Handler(r *ghttp.Request) {
	origin := r.Header.Get("Origin")
	if origin == "" {
		// 非浏览器请求（例如 cURL/自动化测试等无 Origin 场景），放行至鉴权中间件处理
		r.Middleware.Next()
		return
	}

	if !m.isAllowedOrigin(origin) || (r.Host != strings.TrimPrefix(origin, "https://") && !isLocalOrigin(origin)) {
		WriteAPIError(r, security.ErrOriginNotAllowed)
		return
	}

	r.Response.Header().Set("Access-Control-Allow-Origin", origin)
	r.Response.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, HEAD")
	r.Response.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Request-ID, Accept, Origin, X-Requested-With")
	r.Response.Header().Set("Access-Control-Expose-Headers", "X-Request-ID, Retry-After")

	if m.allowPrivateNetwork && r.Header.Get("Access-Control-Request-Private-Network") == "true" {
		r.Response.Header().Set("Access-Control-Allow-Private-Network", "true")
	}

	if r.Method == http.MethodOptions {
		r.Response.WriteStatus(http.StatusOK)
		r.ExitAll()
		return
	}

	r.Middleware.Next()
}
