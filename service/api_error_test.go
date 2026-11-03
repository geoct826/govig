package service

import (
	"context"
	"testing"
)

func TestAPIErrorExtensions(t *testing.T) {
	err := &APIError{Code: EventAuthForbidden, Message: "action not allowed"}
	if err.Error() != "action not allowed" {
		t.Fatalf("Error: %q", err.Error())
	}
	ext := err.Extensions()
	if ext["code"] != EventAuthForbidden {
		t.Fatalf("extensions %+v", ext)
	}
	if (&APIError{}).Extensions() != nil {
		t.Fatal("empty code should omit extensions")
	}
}

func TestFailReturnsAPIError(t *testing.T) {
	c := ContextDetail{Ctx: context.Background(), FunctionName: "TestFail", TranID: "t1"}
	err := Fail(&c, "WARNING", EventAuthInvalid, "invalid token")
	api, ok := err.(*APIError)
	if !ok || api.Code != EventAuthInvalid || api.Message != "invalid token" {
		t.Fatalf("got %#v", err)
	}
}

func TestFailOpaqueHidesLogEvent(t *testing.T) {
	c := ContextDetail{Ctx: context.Background(), FunctionName: "TestFailOpaque", TranID: "t1"}
	err := FailOpaque(&c, "WARNING", "auth.password_incorrect", "email/password not found")
	api, ok := err.(*APIError)
	if !ok || api.Code != EventAuthError || api.Message != "email/password not found" {
		t.Fatalf("got %#v", err)
	}
}
