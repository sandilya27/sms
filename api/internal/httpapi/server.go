package httpapi

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sandilya27/sms/api/internal/config"
)

const SessionCookie = "session"

// Meta is read from every request before routing.
type Meta struct {
	RequestID string
	IP        string
	UserAgent string
	Token     string
}

type metaKey struct{}

func MetaFrom(ctx context.Context) Meta { m, _ := ctx.Value(metaKey{}).(Meta); return m }

// New returns the router for modules to add routes to, and the finished handler.
func New(cfg config.Config, pool *pgxpool.Pool) (Router, http.Handler, error) {
	mux := http.NewServeMux()
	hc := huma.DefaultConfig("School ERP API", "1")
	hc.DocsPath, hc.OpenAPIPath, hc.SchemasPath = "", "", "" // the spec is a file: docs/openapi.json
	hc.CreateHooks = nil
	api := humago.New(mux, hc)

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		if err := pool.Ping(r.Context()); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("ok"))
	})

	// Rejects state-changing requests that other websites make with our cookies.
	csrf := http.NewCrossOriginProtection()
	if err := csrf.AddTrustedOrigin(cfg.WebOrigin); err != nil {
		return Router{}, nil, err
	}
	return Router{API: api, Pool: pool}, withMeta(cfg, csrf.Handler(mux)), nil
}

func withMeta(cfg config.Config, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		m := Meta{RequestID: uuid.NewString(), IP: clientIP(cfg, r), UserAgent: r.UserAgent()}
		if len(m.UserAgent) > 300 {
			m.UserAgent = m.UserAgent[:300]
		}
		if c, err := r.Cookie(SessionCookie); err == nil {
			m.Token = c.Value
		}
		w.Header().Set("X-Request-ID", m.RequestID)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		rec := &recorder{ResponseWriter: w, status: http.StatusOK}
		defer func() {
			if p := recover(); p != nil {
				slog.Error("panic", "request_id", m.RequestID, "panic", p, "stack", string(debug.Stack()))
				http.Error(rec, "Something went wrong.", http.StatusInternalServerError)
			}
			slog.Info("request", "method", r.Method, "path", r.URL.Path, "status", rec.status,
				"ms", time.Since(start).Milliseconds(), "request_id", m.RequestID)
		}()
		next.ServeHTTP(rec, r.WithContext(context.WithValue(r.Context(), metaKey{}, m)))
	})
}

type recorder struct {
	http.ResponseWriter
	status int
}

func (r *recorder) WriteHeader(code int)        { r.status = code; r.ResponseWriter.WriteHeader(code) }
func (r *recorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

func clientIP(cfg config.Config, r *http.Request) string {
	if cfg.TrustProxy {
		// The last entry is the one our own proxy added; earlier ones can be forged.
		parts := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
		if ip := net.ParseIP(strings.TrimSpace(parts[len(parts)-1])); ip != nil {
			return ip.String()
		}
	}
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	return host
}
