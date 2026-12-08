package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"cloud.google.com/go/datastore"
	passwordvalidator "github.com/wagslane/go-password-validator"
	"golang.org/x/crypto/bcrypt"

	"github.com/geoct826/govig/helper"
	"github.com/geoct826/govig/model"
)

const (
	bootstrapPersonKind = "Person"
	bootstrapEmailKind  = "EmailAddress"
	bootstrapUserKind   = "User"
	bootstrapShibKind   = "Shibboleth"
	bootstrapScopeKind  = "Scope"

	bootstrapPasswordCost  = 12
	bootstrapMinEntropy    = 60.0
	bootstrapLocalPath = "/_local/bootstrap-admin"
)

type bootstrapPerson struct {
	ID          string `datastore:"ID"`
	Email       string `datastore:"Email"`
	FirstName   string `datastore:"FirstName"`
	LastName    string `datastore:"LastName"`
	Validated   bool   `datastore:"Validated"`
	CreatedTime string `datastore:"CreatedTime"`
	UpdatedTime string `datastore:"UpdatedTime"`
}

type bootstrapEmailClaim struct {
	PersonId string `datastore:"PersonId,noindex"`
}

type bootstrapUser struct {
	ID       string `datastore:"ID"`
	UserId   string `datastore:"UserId"`
	PersonId string `datastore:"PersonId"`
}

type bootstrapShibboleth struct {
	Challenge string `datastore:"Challenge"`
}

type bootstrapScope struct {
	ID         string `datastore:"ID"`
	UserId     string `datastore:"UserId"`
	Model      string `datastore:"Model"`
	Permission int32  `datastore:"Permission"`
}

func runBootstrapAdmin(root string, args []string) error {
	fs := flag.NewFlagSet("bootstrap-admin", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	emailFlag := fs.String("email", "", "admin email (required)")
	projectFlag := fs.String("project", "", "GCP project id (ADC against that project; omit for local govigdev)")
	passwordReset := fs.Bool("password-reset", false, "set a new password and drop refresh sessions for an existing admin")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*emailFlag) == "" {
		return errors.New("bootstrap-admin: --email is required")
	}
	email, err := model.NormalizeEmail(*emailFlag)
	if err != nil {
		return fmt.Errorf("bootstrap-admin: %w", err)
	}

	project := strings.TrimSpace(*projectFlag)
	if project == "" {
		return bootstrapAdminLocal(root, email, *passwordReset)
	}
	if host := strings.TrimSpace(os.Getenv("DATASTORE_EMULATOR_HOST")); host != "" {
		fmt.Fprintln(os.Stderr, "bootstrap-admin: warning: DATASTORE_EMULATOR_HOST is set; writes go to the emulator, not production Datastore")
	} else {
		fmt.Fprintf(os.Stderr, "bootstrap-admin: using ADC for project %s\n", project)
	}

	ctx := context.Background()
	client, err := datastore.NewClient(ctx, project)
	if err != nil {
		return fmt.Errorf("bootstrap-admin: datastore client: %w", err)
	}
	defer client.Close()

	result, err := bootstrapAdminCloud(ctx, client, email, *passwordReset)
	if err != nil {
		return err
	}
	printBootstrapResult(result)
	return nil
}

func bootstrapAdminLocal(root, email string, passwordReset bool) error {
	body, err := json.Marshal(map[string]any{"email": email, "passwordReset": passwordReset})
	if err != nil {
		return err
	}
	status, raw, err := postLocalBootstrap(root, bootstrapLocalPath, body)
	if err != nil {
		return fmt.Errorf("bootstrap-admin: %w", err)
	}
	if status == http.StatusNotFound {
		return errors.New("bootstrap-admin: local endpoint missing (rebuild/restart govigdev; secret must be set)")
	}
	if status != http.StatusOK {
		msg := strings.TrimSpace(string(raw))
		if msg == "" {
			msg = http.StatusText(status)
		}
		return fmt.Errorf("bootstrap-admin: %s", msg)
	}
	var result bootstrapResult
	if err := json.Unmarshal(raw, &result); err != nil {
		return fmt.Errorf("bootstrap-admin: decode: %w", err)
	}
	printBootstrapResult(&result)
	return nil
}

func printBootstrapResult(result *bootstrapResult) {
	fmt.Printf("email: %s\n", result.Email)
	fmt.Printf("userId: %s\n", result.UserId)
	fmt.Printf("personId: %s\n", result.PersonId)
	fmt.Printf(
		"scopes: person:%d scope:%d device:%d job:%d\n",
		model.PermAdmin,
		model.PermAdmin,
		model.PermAdmin,
		model.PermAdmin,
	)
	if result.Password != "" {
		fmt.Printf("password: %s\n", result.Password)
		fmt.Println("store this password now; it is not saved anywhere else")
	} else {
		fmt.Println("password: unchanged (account already existed)")
	}
}

type bootstrapResult struct {
	Email    string `json:"email"`
	UserId   string `json:"userId"`
	PersonId string `json:"personId"`
	Password string `json:"password,omitempty"`
}

func bootstrapAdminCloud(ctx context.Context, client *datastore.Client, email string, passwordReset bool) (*bootstrapResult, error) {
	personId, err := lookupPersonIdByEmail(ctx, client, email)
	if err != nil {
		return nil, err
	}

	created := false
	var password string
	userId := personId
	if personId == "" {
		personId, err = model.RandomID()
		if err != nil {
			return nil, err
		}
		userId = personId
		password, err = randomAdminPassword()
		if err != nil {
			return nil, err
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(password), bootstrapPasswordCost)
		if err != nil {
			return nil, err
		}
		now := time.Now().Format(time.RFC3339)
		person := &bootstrapPerson{
			ID:          personId,
			Email:       email,
			FirstName:   "Govig",
			LastName:    "Admin",
			Validated:   true,
			CreatedTime: now,
			UpdatedTime: now,
		}
		if err := putPersonWithEmail(ctx, client, person); err != nil {
			return nil, err
		}
		userKeyName := personId + "-" + personId
		user := &bootstrapUser{ID: userKeyName, UserId: personId, PersonId: personId}
		if _, err := client.Put(ctx, datastore.NameKey(bootstrapUserKind, userKeyName, nil), user); err != nil {
			return nil, err
		}
		shibKey := helper.FNVHash(personId)
		if _, err := client.Put(ctx, datastore.NameKey(bootstrapShibKind, shibKey, nil), &bootstrapShibboleth{Challenge: string(hash)}); err != nil {
			return nil, err
		}
		created = true
	} else {
		var person bootstrapPerson
		if err := client.Get(ctx, datastore.NameKey(bootstrapPersonKind, personId, nil), &person); err != nil {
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
			person.UpdatedTime = time.Now().Format(time.RFC3339)
			if _, err := client.Put(ctx, datastore.NameKey(bootstrapPersonKind, personId, nil), &person); err != nil {
				return nil, err
			}
		}
		user, err := lookupUserByPersonId(ctx, client, personId)
		if err != nil {
			return nil, err
		}
		if user == nil {
			password, err = randomAdminPassword()
			if err != nil {
				return nil, err
			}
			hash, err := bcrypt.GenerateFromPassword([]byte(password), bootstrapPasswordCost)
			if err != nil {
				return nil, err
			}
			userKeyName := personId + "-" + personId
			user = &bootstrapUser{ID: userKeyName, UserId: personId, PersonId: personId}
			if _, err := client.Put(ctx, datastore.NameKey(bootstrapUserKind, userKeyName, nil), user); err != nil {
				return nil, err
			}
			shibKey := helper.FNVHash(personId)
			if _, err := client.Put(ctx, datastore.NameKey(bootstrapShibKind, shibKey, nil), &bootstrapShibboleth{Challenge: string(hash)}); err != nil {
				return nil, err
			}
			created = true
		} else {
			userId = user.UserId
			if passwordReset {
				password, err = randomAdminPassword()
				if err != nil {
					return nil, err
				}
				hash, err := bcrypt.GenerateFromPassword([]byte(password), bootstrapPasswordCost)
				if err != nil {
					return nil, err
				}
				shibKey := helper.FNVHash(userId)
				if _, err := client.Put(ctx, datastore.NameKey(bootstrapShibKind, shibKey, nil), &bootstrapShibboleth{Challenge: string(hash)}); err != nil {
					return nil, err
				}
				if err := deleteSessionsByUserId(ctx, client, userId); err != nil {
					return nil, err
				}
				created = true
			}
		}
	}

	if err := putAdminScopes(ctx, client, userId); err != nil {
		return nil, err
	}

	out := &bootstrapResult{Email: email, UserId: userId, PersonId: personId}
	if created {
		out.Password = password
	}
	return out, nil
}

func deleteSessionsByUserId(ctx context.Context, client *datastore.Client, userId string) error {
	q := datastore.NewQuery("Session").FilterField("UserId", "=", userId).KeysOnly()
	keys, err := client.GetAll(ctx, q, nil)
	if err != nil {
		return err
	}
	if len(keys) == 0 {
		return nil
	}
	return client.DeleteMulti(ctx, keys)
}

func lookupPersonIdByEmail(ctx context.Context, client *datastore.Client, email string) (string, error) {
	var claim bootstrapEmailClaim
	err := client.Get(ctx, datastore.NameKey(bootstrapEmailKind, email, nil), &claim)
	if err == nil && claim.PersonId != "" {
		return claim.PersonId, nil
	}
	if err != nil && !errors.Is(err, datastore.ErrNoSuchEntity) {
		return "", err
	}
	q := datastore.NewQuery(bootstrapPersonKind).FilterField("Email", "=", email).KeysOnly().Limit(1)
	keys, err := client.GetAll(ctx, q, nil)
	if err != nil {
		return "", err
	}
	if len(keys) == 0 {
		return "", nil
	}
	return keys[0].Name, nil
}

func lookupUserByPersonId(ctx context.Context, client *datastore.Client, personId string) (*bootstrapUser, error) {
	q := datastore.NewQuery(bootstrapUserKind).FilterField("PersonId", "=", personId).Limit(1)
	var users []bootstrapUser
	if _, err := client.GetAll(ctx, q, &users); err != nil {
		return nil, err
	}
	if len(users) == 0 {
		return nil, nil
	}
	return &users[0], nil
}

func putPersonWithEmail(ctx context.Context, client *datastore.Client, person *bootstrapPerson) error {
	_, err := client.RunInTransaction(ctx, func(tx *datastore.Transaction) error {
		var claim bootstrapEmailClaim
		emailKey := datastore.NameKey(bootstrapEmailKind, person.Email, nil)
		err := tx.Get(emailKey, &claim)
		if err == nil && claim.PersonId != person.ID {
			return model.ErrEmailTaken
		}
		if err != nil && !errors.Is(err, datastore.ErrNoSuchEntity) {
			return err
		}
		if _, err := tx.Put(emailKey, &bootstrapEmailClaim{PersonId: person.ID}); err != nil {
			return err
		}
		_, err = tx.Put(datastore.NameKey(bootstrapPersonKind, person.ID, nil), person)
		return err
	})
	return err
}

func putAdminScopes(ctx context.Context, client *datastore.Client, userId string) error {
	for _, name := range []string{"person", "scope", "device", "job"} {
		id := helper.FNVHash(userId + "-" + name)
		row := &bootstrapScope{
			ID:         id,
			UserId:     userId,
			Model:      name,
			Permission: model.PermAdmin,
		}
		if _, err := client.Put(ctx, datastore.NameKey(bootstrapScopeKind, id, nil), row); err != nil {
			return err
		}
	}
	return nil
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
	return "", errors.New("bootstrap-admin: could not generate a strong password")
}
