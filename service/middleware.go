package service

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/geoct826/govig/cache"
	"github.com/geoct826/govig/helper"

	"google.golang.org/appengine/v2"
)

type ContextDetail struct {
	Ctx          context.Context
	FunctionName string
	TranID       string
}

type contextKey string

const (
	GaeContextKey     contextKey = "GAE"
	TranIDKey         contextKey = "TranID"
	UserIdKey         contextKey = "UserId"
	RefreshToken      contextKey = "RefreshToken"
	ResponseWriterKey contextKey = "ResponseWriter"
	SessionIDKey      contextKey = "SessionID"
	bearerSessionKey  contextKey = "AccessSessionID"
	PublicBaseURLKey  contextKey = "PublicBaseURL"
	UserIPKey         contextKey = "UserIP"
	authKey           contextKey = "Auth"
	operationKey      contextKey = "Operation"
	queueKey          contextKey = "Queue"
	cloudTraceKey     contextKey = "CloudTrace"
	requestMetaKey    contextKey = "RequestMeta"
	gaClientIDKey     contextKey = "GAClientID"
	deviceIDKey       contextKey = "DeviceID"
	userAgentKey      contextKey = "UserAgent"
)

const (
	gaClientIDHeader = "X-GA-Client-Id"
	deviceIDHeader   = "X-Govig-Device-Id"
)

func (c *ContextDetail) bind(ctx context.Context) context.Context {
	c.Ctx = ctx
	return ctx
}

func setCORS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-GA-Client-Id, X-Govig-Device-Id")
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	switch allow := corsAllowOrigin(origin); allow {
	case "":
		// Request Origin not on the allowlist — omit Allow-Origin.
	case "*":
		w.Header().Set("Access-Control-Allow-Origin", "*")
	default:
		w.Header().Set("Access-Control-Allow-Origin", allow)
		w.Header().Set("Vary", "Origin")
	}
}

// corsAllowOrigin picks Access-Control-Allow-Origin from CORS_ORIGINS.
// Empty or "*" allows any origin as "*". Otherwise the request Origin must match a listed value.
func corsAllowOrigin(requestOrigin string) string {
	raw := strings.TrimSpace(os.Getenv("CORS_ORIGINS"))
	if raw == "" || raw == "*" {
		return "*"
	}
	for _, part := range strings.Split(raw, ",") {
		allowed := strings.TrimRight(strings.TrimSpace(part), "/")
		if allowed == "" {
			continue
		}
		if allowed == "*" {
			return "*"
		}
		if requestOrigin != "" && strings.TrimRight(requestOrigin, "/") == allowed {
			return requestOrigin
		}
	}
	return ""
}

func enrichRequest(r *http.Request) (context.Context, string) {
	ctx := appengine.NewContext(r)
	tranID := helper.GenerateTranID()
	ctx = context.WithValue(ctx, requestMetaKey, &requestMeta{})
	ctx = context.WithValue(ctx, TranIDKey, tranID)
	ctx = context.WithValue(ctx, UserIPKey, clientIP(r))
	ctx = context.WithValue(ctx, PublicBaseURLKey, publicBaseURL(r))
	if tr, ok := cloudTraceOf(r); ok {
		ctx = context.WithValue(ctx, cloudTraceKey, tr)
	}
	if q := strings.TrimSpace(r.Header.Get("X-AppEngine-QueueName")); q != "" {
		ctx = context.WithValue(ctx, queueKey, q)
	}
	if op := graphqlOperation(r); op != "" {
		ctx = context.WithValue(ctx, operationKey, op)
	}
	if id := strings.TrimSpace(r.Header.Get(gaClientIDHeader)); id != "" {
		if len(id) > 128 {
			id = id[:128]
		}
		ctx = context.WithValue(ctx, gaClientIDKey, id)
	}
	if id := strings.TrimSpace(r.Header.Get(deviceIDHeader)); id != "" {
		if len(id) > 64 {
			id = id[:64]
		}
		ctx = context.WithValue(ctx, deviceIDKey, id)
	}
	if ua := strings.TrimSpace(r.Header.Get("User-Agent")); ua != "" {
		if len(ua) > 256 {
			ua = ua[:256]
		}
		ctx = context.WithValue(ctx, userAgentKey, ua)
	}
	return ctx, tranID
}

func applyBearer(ctx context.Context, c *ContextDetail, header string) context.Context {
	header = strings.TrimSpace(header)
	if header == "" {
		return c.bind(context.WithValue(ctx, authKey, "anonymous"))
	}
	userID, sessionID, reason := bearerUserID(ctx, header)
	if reason != "" {
		ctx = c.bind(context.WithValue(ctx, authKey, "invalid"))
		Event(c, "WARNING", "auth.invalid", reason)
		return ctx
	}
	ctx = context.WithValue(ctx, UserIdKey, userID)
	ctx = context.WithValue(ctx, bearerSessionKey, sessionID)
	ctx = context.WithValue(ctx, authKey, "user")
	NoteUser(ctx, userID)
	return c.bind(ctx)
}

func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "OPTIONS" {
			setCORS(w, r)
			w.Header().Set("Access-Control-Max-Age", "3600")
			w.WriteHeader(http.StatusOK)
			return
		}

		setCORS(w, r)

		start := time.Now()
		ctx, tranID := enrichRequest(r)
		c := ContextDetail{
			Ctx:          ctx,
			FunctionName: "Middleware",
			TranID:       tranID,
		}
		ctx = applyBearer(ctx, &c, r.Header.Get("Authorization"))
		ctx = applyRefreshCookie(ctx, w, r, &c)
		ctx = c.bind(context.WithValue(ctx, GaeContextKey, ctx))

		rec := &statusRecorder{ResponseWriter: w, capture: r.URL.Path == "/graphql"}
		next.ServeHTTP(rec, r.WithContext(ctx))
		logRequest(&c, r, rec, start)
	})
}

func applyRefreshCookie(ctx context.Context, w http.ResponseWriter, r *http.Request, c *ContextDetail) context.Context {
	cookie, err := r.Cookie(RefreshCookieName)
	if err != nil || strings.TrimSpace(cookie.Value) == "" {
		return ctx
	}

	claims, err := VerifyToken(cookie.Value)
	if err != nil || claims == nil || claims.RefreshToken == "" || claims.SessionID == "" {
		if GetUserId(ctx) == "" {
			ctx = c.bind(context.WithValue(ctx, authKey, "invalid"))
		}
		Event(c, "WARNING", "auth.refresh_invalid", "clearing invalid refresh cookie")
		ClearRefreshCookieWriter(w)
		return ctx
	}

	ctx = context.WithValue(ctx, RefreshToken, claims.RefreshToken)
	ctx = context.WithValue(ctx, SessionIDKey, claims.SessionID)
	c.bind(ctx)
	Event(c, "INFO", "auth.refresh", "refresh cookie found")
	return ctx
}

// ContextWithRefreshJWT puts refresh secret + session id on ctx from a refresh JWT
// (body arg for Expo clients that cannot rely on the HttpOnly cookie).
func ContextWithRefreshJWT(ctx context.Context, jwt string) (context.Context, error) {
	claims, err := VerifyToken(strings.TrimSpace(jwt))
	if err != nil || claims == nil || claims.RefreshToken == "" || claims.SessionID == "" {
		if err != nil {
			return ctx, err
		}
		return ctx, errors.New("invalid refresh token")
	}
	ctx = context.WithValue(ctx, RefreshToken, claims.RefreshToken)
	ctx = context.WithValue(ctx, SessionIDKey, claims.SessionID)
	return ctx, nil
}

func bearerUserID(ctx context.Context, authHeader string) (userID, sessionID, reason string) {
	if authHeader == "" {
		return "", "", ""
	}
	parts := strings.SplitN(authHeader, " ", 2)
	tokenString := ""
	if len(parts) == 2 {
		tokenString = strings.TrimSpace(parts[1])
	}
	if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") || tokenString == "" {
		return "", "", "invalid token: malformed authorization header"
	}

	claims, err := VerifyToken(tokenString)
	if err != nil || claims == nil {
		if err != nil && !strings.Contains(err.Error(), tokenString) {
			return "", "", "invalid token: " + clip(err.Error(), 300)
		}
		return "", "", "invalid token"
	}
	if claims.RefreshToken != "" {
		return "", "", "invalid token: refresh token cannot be used as a bearer"
	}
	if claims.UserId == "" {
		return "", "", "invalid token: missing identity"
	}
	if claims.SessionID == "" {
		return "", "", "invalid token: missing session"
	}
	alive, err := cache.AccessSessionAlive(ctx, claims.SessionID, claims.UserId)
	if err != nil {
		return "", "", "invalid token: session cache unavailable"
	}
	if !alive {
		return "", "", "invalid token"
	}
	return claims.UserId, claims.SessionID, ""
}

func GetTranID(ctx context.Context) string {
	tranID, ok := ctx.Value(TranIDKey).(string)
	if !ok {
		return ""
	}
	return tranID
}

func GetGAEContext(ctx context.Context) context.Context {
	gaeCtx, ok := ctx.Value(GaeContextKey).(context.Context)
	if !ok {
		return ctx
	}
	return gaeCtx
}

func GetUserId(ctx context.Context) string {
	userId, ok := ctx.Value(UserIdKey).(string)
	if !ok {
		return ""
	}
	return userId
}

// GetAuth is "user", "anonymous", or "invalid" from the bearer check.
func GetAuth(ctx context.Context) string {
	auth, ok := ctx.Value(authKey).(string)
	if !ok {
		return ""
	}
	return auth
}

func GetRefreshToken(ctx context.Context) string {
	refreshToken, ok := ctx.Value(RefreshToken).(string)
	if !ok {
		return ""
	}
	return refreshToken
}

func GetSessionID(ctx context.Context) string {
	sessionId, ok := ctx.Value(SessionIDKey).(string)
	if !ok {
		return ""
	}
	return sessionId
}

func GetAccessSessionID(ctx context.Context) string {
	id, _ := ctx.Value(bearerSessionKey).(string)
	return id
}

func GetDeviceID(ctx context.Context) string {
	id, ok := ctx.Value(deviceIDKey).(string)
	if !ok {
		return ""
	}
	return id
}

// ContextWithDeviceID attaches a device id for tests and internal callers.
func ContextWithDeviceID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, deviceIDKey, id)
}

func GetUserAgent(ctx context.Context) string {
	ua, ok := ctx.Value(userAgentKey).(string)
	if !ok {
		return ""
	}
	return ua
}

func GetUserIP(ctx context.Context) string {
	ip, ok := ctx.Value(UserIPKey).(string)
	if !ok || ip == "" {
		return "unknown"
	}
	return ip
}

// GetGAClientID is the browser GA4 client_id from X-GA-Client-Id, or empty.
func GetGAClientID(ctx context.Context) string {
	id, _ := ctx.Value(gaClientIDKey).(string)
	return id
}

func clientIP(r *http.Request) string {
	// X-Appengine-User-IP is set by App Engine. RemoteAddr covers the local dev server.
	if ip := strings.TrimSpace(r.Header.Get("X-Appengine-User-IP")); ip != "" {
		return ip
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil || host == "" {
		if r.RemoteAddr != "" {
			return r.RemoteAddr
		}
		return "unknown"
	}
	return host
}

func GetPublicBaseURL(ctx context.Context) string {
	baseURL, ok := ctx.Value(PublicBaseURLKey).(string)
	if !ok {
		return ""
	}
	return baseURL
}

// PublicBaseURL is the site origin from PUBLIC_BASE_URL, with no trailing slash.
// An empty value means the caller should use the request host.
func PublicBaseURL() string {
	return strings.TrimRight(strings.TrimSpace(os.Getenv("PUBLIC_BASE_URL")), "/")
}

func publicBaseURL(r *http.Request) string {
	if base := PublicBaseURL(); base != "" {
		return base
	}
	if r == nil {
		return ""
	}
	host := r.Host
	if host == "" {
		return ""
	}
	scheme := "https"
	if proto := strings.ToLower(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto"))); proto == "http" || proto == "https" {
		scheme = proto
	} else if r.TLS == nil {
		scheme = "http"
	}
	return scheme + "://" + host
}

func GetResponseWriter(ctx context.Context) http.ResponseWriter {
	writer, ok := ctx.Value(ResponseWriterKey).(http.ResponseWriter)
	if !ok {
		return nil
	}
	return writer
}
