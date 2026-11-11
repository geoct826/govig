package feature

import "github.com/geoct826/govig/service"

// Root field access for the GraphQL gate. Unknown fields default to RootUser.
// sessionDelete and sessionRefresh stay public here; the resolvers own the
// refresh-cookie check so an expired access token can still sign out or refresh.
var rootAuth = map[string]service.RootAccess{
	"health":                  service.RootPublic,
	"emailVerification":       service.RootPublic,
	"emailChangeLink":         service.RootPublic,
	"sessionLogin":            service.RootPublic,
	"sessionDelete":           service.RootPublic,
	"sessionRefresh":          service.RootPublic,
	"personRegister":          service.RootPublic,
	"personRegisterRestart":   service.RootPublic,
	"emailVerify":             service.RootPublic,
	"emailVerificationResend": service.RootPublic,
	"inviteAccept":            service.RootPublic,
	"emailChangeVerify":       service.RootPublic,
	"passwordForget":          service.RootPublic,
	"passwordReset":           service.RootPublic,
	"sitePage":                service.RootPublic,
	"sitePagesNav":            service.RootPublic,
	"__schema":                service.RootPublic,
	"__type":                  service.RootPublic,

	"session": service.RootOptional,
	"person":  service.RootOptional,

	"persons":        service.RootUser,
	"sessionsDelete": service.RootUser,
	"personInvite":   service.RootUser,
	"personUpdate":   service.RootUser,
	"emailChange":    service.RootUser,
	"passwordChange": service.RootUser,
	"scopeCreate":    service.RootUser,
	"pages":          service.RootUser,
	"pageBlocks":     service.RootUser,
	"pageCreate":     service.RootUser,
	"pageUpdate":     service.RootUser,
	"pageDelete":     service.RootUser,
	"blockCreate":    service.RootUser,
	"blockUpdate":    service.RootUser,
	"blockDelete":    service.RootUser,
}

// ClassifyRoot is the GraphQL gate classifier for composed schema root fields.
func ClassifyRoot(field string) (service.RootAccess, bool) {
	access, ok := rootAuth[field]
	return access, ok
}
