package account

import (
	"testing"

	"github.com/geoct826/govig/model"
	"github.com/geoct826/govig/service"
)

func TestPersonDetailValidated(t *testing.T) {
	r := newPersonDetail(service.ContextDetail{}, "u1", "u1", "p1", &model.Person{
		Email:     "ada@example.com",
		Validated: true,
	})
	if !r.Validated() {
		t.Fatal("expected validated true")
	}
	r2 := newPersonDetail(service.ContextDetail{}, "u1", "u1", "p1", &model.Person{
		Email:     "ada@example.com",
		Validated: false,
	})
	if r2.Validated() {
		t.Fatal("expected validated false")
	}
}
