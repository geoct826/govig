package account

import (
	"context"
	"strings"
	"time"

	"github.com/geoct826/govig/feature/account/store"
	"github.com/geoct826/govig/service"
)

type signupTokenStatusResolver struct {
	valid     bool
	reason    string
	expiresAt string
}

func (r *signupTokenStatusResolver) Valid() bool     { return r.valid }
func (r *signupTokenStatusResolver) Reason() string  { return r.reason }
func (r *signupTokenStatusResolver) ExpiresAt() string { return r.expiresAt }

func blankSignupTokenStatus() *signupTokenStatusResolver {
	return &signupTokenStatusResolver{reason: "invalid"}
}

func (r *Resolver) SignupTokenStatus(ctx context.Context, args struct{ Token string }) (*signupTokenStatusResolver, error) {
	c := newContext(ctx, "Signup Token Status")
	token := strings.TrimSpace(args.Token)
	out := blankSignupTokenStatus()
	allowed, err := store.SignupTokenStatusRateAllowed(c.Ctx, service.GetUserIP(ctx))
	if err != nil || !allowed {
		return out, nil
	}
	st := store.EmailVerificationSignupStatus(c.Ctx, token, time.Now())
	out.valid = st.Valid
	out.reason = st.Reason
	if !st.ExpiresAt.IsZero() {
		out.expiresAt = st.ExpiresAt.Format(time.RFC3339)
	}
	return out, nil
}