package service

import (
	"context"
	"net/http"
	"strings"

	"backend/helper"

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
)

func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Handle CORS preflight requests
		if r.Method == "OPTIONS" {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Max-Age", "3600")
			w.WriteHeader(http.StatusOK)
			return
		}

		// Set CORS headers for all requests
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		ctx := appengine.NewContext(r)
		tranID := helper.GenerateTranID()

		c := ContextDetail{
			Ctx:          ctx,
			FunctionName: "Middleware",
			TranID:       tranID,
		}

		Logger(&c, "started")
		// Store both GAE context and TranID in the request context
		ctxWithValues := context.WithValue(r.Context(), GaeContextKey, ctx)
		ctxWithValues = context.WithValue(ctxWithValues, TranIDKey, tranID)

		Logger(&c, "checking jwt")
		authHeader := r.Header.Get("Authorization")
		if authHeader != "" {
			// Extract Bearer token
			parts := strings.Split(authHeader, " ")
			if len(parts) == 2 && strings.ToLower(parts[0]) == "bearer" {
				tokenString := parts[1]
				claims, err := VerifyToken(tokenString)
				if err == nil && claims != nil {
					if claims.RefreshToken != "" {
						ctxWithValues = context.WithValue(ctxWithValues, RefreshToken, claims.RefreshToken)
						ctxWithValues = context.WithValue(ctxWithValues, SessionIDKey, claims.SessionID)
						Logger(&c, "refresh token found")
					} else {
						//id := helper.FNVHash(claims.UserId)
						ctxWithValues = context.WithValue(ctxWithValues, UserIdKey, claims.UserId)
						Logger(&c, "user id: "+claims.UserId)
					}
				} else {
					Logger(&c, "invalid token: "+err.Error())
				}
			}
		} else {
			Logger(&c, "no token found")
		}

		next.ServeHTTP(w, r.WithContext(ctxWithValues))
		Logger(&c, "completed")
	})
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

func GetResponseWriter(ctx context.Context) http.ResponseWriter {
	writer, ok := ctx.Value(ResponseWriterKey).(http.ResponseWriter)
	if !ok {
		return nil
	}
	return writer
}
