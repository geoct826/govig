package account

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	passwordvalidator "github.com/wagslane/go-password-validator"

	"github.com/geoct826/govig/feature/account/store"
	"github.com/geoct826/govig/helper"
	"github.com/geoct826/govig/model"
	"github.com/geoct826/govig/service"
)

const (
	bootstrapSecretHeader      = "X-Govig-Bootstrap-Secret"
	bootstrapPath              = "/_local/bootstrap-admin"
	bootstrapMinEntropy        = 60.0
	defaultBootstrapSecretFile = "env/dev/bootstrap_secret"
)

var (
	bootstrapSecretMu   sync.Mutex
	bootstrapSecret     string
	bootstrapSecretRead bool
)

// BootstrapResult is the outcome of BootstrapAdmin.
type BootstrapResult struct {
	Email    string `json:"email"`
	UserId   string `json:"userId"`
	PersonId string `json:"personId"`
	Password string `json:"password,omitempty"`
}

// BootstrapAdmin creates a validated person+user when missing and ensures
// person PermAdmin and scope PermAdmin. Re-run does not reset an existing password.
func BootstrapAdmin(ctx context.Context, email string) (*BootstrapResult, error) {
	email, err := model.NormalizeEmail(email)
	if err != nil {
		return nil, err
	}

	personId, err := model.PersonEmailCheck(ctx, email)
	if err != nil {
		return nil, err
	}

	created := false
	var password string
	if personId == "" {
		personId, err = model.RandomID()
		if err != nil {
			return nil, err
		}
		password, err = randomAdminPassword()
		if err != nil {
			return nil, err
		}
		hash, err := helper.CryptHash(password, store.PasswordBcryptCost)
		if err != nil {
			return nil, err
		}
		now := time.Now().Format(time.RFC3339)
		person := &model.Person{
			Id:          personId,
			Email:       email,
			FirstName:   "Govig",
			LastName:    "Admin",
			Validated:   true,
			CreatedTime: now,
			UpdatedTime: now,
		}
		if err := model.PersonSave(ctx, person); err != nil {
			return nil, err
		}
		if _, err := model.UserSave(ctx, personId); err != nil {
			return nil, err
		}
		if err := store.ShibbolethSaveHash(ctx, personId, hash); err != nil {
			return nil, err
		}
		created = true
	} else {
		person, err := model.PersonGet(ctx, personId)
		if err != nil {
			return nil, err
		}
		if !person.Validated || person.FirstName == "" || person.LastName == "" {
			person.Validated = true
			if person.FirstName == "" {
				person.FirstName = "Govig"
			}
			if person.LastName == "" {
				person.LastName = "Admin"
			}
			if err := model.PersonSave(ctx, person); err != nil {
				return nil, err
			}
		}
		user, err := model.UserGetByPersonId(ctx, personId)
		if err != nil {
			return nil, err
		}
		if user == nil {
			password, err = randomAdminPassword()
			if err != nil {
				return nil, err
			}
			hash, err := helper.CryptHash(password, store.PasswordBcryptCost)
			if err != nil {
				return nil, err
			}
			if _, err := model.UserSave(ctx, personId); err != nil {
				return nil, err
			}
			if err := store.ShibbolethSaveHash(ctx, personId, hash); err != nil {
				return nil, err
			}
			created = true
		}
	}

	userId := personId
	for _, name := range []string{"person", "scope"} {
		if err := model.ScopeSave(ctx, userId, name, model.PermAdmin); err != nil {
			return nil, err
		}
	}

	out := &BootstrapResult{Email: email, UserId: userId, PersonId: personId}
	if created {
		out.Password = password
	}
	return out, nil
}

func bootstrapAdminHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	want := localBootstrapSecret()
	if want == "" {
		http.NotFound(w, r)
		return
	}
	got := r.Header.Get(bootstrapSecretHeader)
	if subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	var body struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	result, err := BootstrapAdmin(service.GetGAEContext(r.Context()), strings.TrimSpace(body.Email))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}

func localBootstrapSecret() string {
	if v, ok := os.LookupEnv("BOOTSTRAP_SECRET"); ok {
		return strings.TrimSpace(v)
	}
	bootstrapSecretMu.Lock()
	defer bootstrapSecretMu.Unlock()
	if bootstrapSecretRead {
		return bootstrapSecret
	}
	bootstrapSecretRead = true
	path := strings.TrimSpace(os.Getenv("BOOTSTRAP_SECRET_FILE"))
	if path == "" {
		path = defaultBootstrapSecretFile
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	bootstrapSecret = strings.TrimSpace(string(b))
	return bootstrapSecret
}

func randomAdminPassword() (string, error) {
	for range 8 {
		b := make([]byte, 24)
		if _, err := rand.Read(b); err != nil {
			return "", err
		}
		// Mixed alphabet so entropy checks clear easily; avoid '/' in shell copy-paste.
		password := base64.RawURLEncoding.EncodeToString(b)
		if len(password) > 72 {
			password = password[:72]
		}
		if err := passwordvalidator.Validate(password, bootstrapMinEntropy); err == nil {
			return password, nil
		}
	}
	return "", errors.New("could not generate a strong password")
}
