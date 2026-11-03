package service

import (
	"encoding/json"
	"net/http"
	"strings"
)

// RootAccess is how the GraphQL gate treats a root field before resolvers run.
type RootAccess int

const (
	// RootPublic needs no caller identity. Invalid bearers are ignored.
	RootPublic RootAccess = iota
	// RootOptional may run anonymous. An invalid bearer is refused.
	RootOptional
	// RootUser requires a bearer user id.
	RootUser
)

// RootClassifier returns the access class for a root field name, and whether
// the field is known. Unknown fields are treated as RootUser (default deny).
type RootClassifier func(field string) (RootAccess, bool)

// GraphQLAuth refuses unsigned or invalid-bearer requests that select a root
// field stricter than RootPublic, then calls next. Scope checks stay in resolvers.
func GraphQLAuth(classify RootClassifier, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}
		body, err := readAndRestoreBody(r)
		if err != nil || len(body) == 0 {
			next.ServeHTTP(w, r)
			return
		}
		var params struct {
			Query         string `json:"query"`
			OperationName string `json:"operationName"`
		}
		if json.Unmarshal(body, &params) != nil || strings.TrimSpace(params.Query) == "" {
			next.ServeHTTP(w, r)
			return
		}
		fields, err := RootFields(params.Query, params.OperationName)
		if err != nil || len(fields) == 0 {
			// Let graphql-go report query errors.
			next.ServeHTTP(w, r)
			return
		}
		need := RootPublic
		for _, field := range fields {
			access, ok := classify(field)
			if !ok {
				access = RootUser
			}
			if access > need {
				need = access
			}
		}
		auth := GetAuth(r.Context())
		userID := GetUserId(r.Context())
		switch need {
		case RootUser:
			if userID == "" {
				writeGraphQLAuthError(w, r, "invalid token")
				return
			}
		case RootOptional:
			if auth == "invalid" {
				writeGraphQLAuthError(w, r, "invalid token")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func writeGraphQLAuthError(w http.ResponseWriter, r *http.Request, message string) {
	c := ContextDetail{
		Ctx:          r.Context(),
		FunctionName: "GraphQLAuth",
		TranID:       GetTranID(r.Context()),
	}
	_ = Fail(&c, "WARNING", EventAuthInvalid, message)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"errors": []map[string]any{{
			"message":    message,
			"extensions": map[string]string{"code": EventAuthInvalid},
		}},
	})
}
