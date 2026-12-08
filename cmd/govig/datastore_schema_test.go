package main

import (
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/geoct826/govig/feature/account/store"
	"github.com/geoct826/govig/model"
)

func TestCloudEntitiesMatchAppSchema(t *testing.T) {
	pairs := []struct {
		name string
		app  any
		cli  any
	}{
		{"Person", model.Person{}, bootstrapPerson{}},
		{"EmailAddress", model.EmailClaimPrototype(), bootstrapEmailClaim{}},
		{"User", model.User{}, bootstrapUser{}},
		{"Scope", model.Scope{}, bootstrapScope{}},
		{"Shibboleth", store.Shibboleth{}, bootstrapShibboleth{}},
		{"SitePage", model.SitePage{}, cloudSitePage{}},
		{"SiteBlock", model.SiteBlock{}, cloudSiteBlock{}},
	}
	for _, pair := range pairs {
		appProps := datastoreProps(pair.app)
		cliProps := datastoreProps(pair.cli)
		if len(appProps) == 0 {
			t.Fatalf("%s: app struct has no datastore fields", pair.name)
		}
		names := map[string]bool{}
		for name := range appProps {
			names[name] = true
		}
		for name := range cliProps {
			names[name] = true
		}
		order := make([]string, 0, len(names))
		for name := range names {
			order = append(order, name)
		}
		sort.Strings(order)
		for _, name := range order {
			app, appOK := appProps[name]
			cli, cliOK := cliProps[name]
			if !appOK || !cliOK || app != cli {
				t.Errorf("%s.%s: app %s cli %s", pair.name, name, formatProp(app, appOK), formatProp(cli, cliOK))
			}
		}
	}
}

type datastoreProp struct {
	typ   string
	flags string
}

func datastoreProps(v any) map[string]datastoreProp {
	t := reflect.TypeOf(v)
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	out := make(map[string]datastoreProp)
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		raw, ok := f.Tag.Lookup("datastore")
		if !ok || raw == "" || raw == "-" {
			continue
		}
		parts := strings.Split(raw, ",")
		flags := append([]string(nil), parts[1:]...)
		sort.Strings(flags)
		out[parts[0]] = datastoreProp{typ: f.Type.String(), flags: strings.Join(flags, ",")}
	}
	return out
}

func formatProp(p datastoreProp, ok bool) string {
	if !ok {
		return "missing"
	}
	if p.flags == "" {
		return p.typ
	}
	return p.typ + " " + p.flags
}
