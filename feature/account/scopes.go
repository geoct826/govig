package account

// Scopes are the scope model names this domain checks with require / scopeAllows.
// Wiregen concatenates every domain's Scopes into feature.ScopeModels.
var Scopes = []string{
	"person",
	"session",
	"scope",
	"device",
}
