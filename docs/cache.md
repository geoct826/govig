# Cache

As built. Shared memcache lives in `cache/`. App Engine memcache is the store. Keys are namespaced strings. Values are plain strings. Callers pick the TTL. `cache.DefaultTTL` is 15 minutes.

## API

`cache.Get`, `cache.Set`, `cache.Delete`, and `cache.DeleteMulti` wrap the platform client. A miss on get is `( "", false, nil )`. A miss on delete is ignored.

New domains add a small file next to these helpers (or functions in that file) with a key prefix for their kind of entry. Do not reuse another prefix. Do not store secrets that must survive a cold cache; memcache is a hint with a Datastore or JWT ceiling behind it.

## Access sessions

Prefix `access:session:`. The key is that prefix plus the refresh session id. The value is the user id. `AccessJWT` writes the entry for the access-token TTL (15 minutes). Bearer middleware verifies the JWT, then requires that entry to match the claim user id. A miss or mismatch is `invalid token`. The Vite client then runs `sessionRefresh`, which writes a new grant, and retries.

Sign-out of one device (`SessionDelete`) and trim of old sessions delete that session’s cache entry so other devices keep working. `SessionsDeleteByUserId` deletes every session’s entry for that user.

## User scopes

Prefix `scope:user:`. The key is that prefix plus the user id. The value is the user’s `model:permission` lines joined by newlines (same shape `ScopesGetFromUserId` returns). TTL is `cache.DefaultTTL` (15 minutes). `ScopesGetFromUserId` and `ScopeGetFromUserId` read through this cache; a miss loads Datastore and fills the entry. `ScopeSave` deletes the user’s entry so the next read sees the new grant. `ScopeSave` also rejects model names outside `feature.ScopeModels()` (see `docs/feature.md`). A memcache read error falls through to Datastore.
