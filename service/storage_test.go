package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSniffImageExt(t *testing.T) {
	jpeg := []byte{0xff, 0xd8, 0xff, 0xe0, 0, 0, 0, 0}
	ext, ct, ok := SniffImageExt(jpeg)
	if !ok || ext != "jpg" || ct != "image/jpeg" {
		t.Fatalf("%q %q %v", ext, ct, ok)
	}
	png := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0, 0, 0, 0}
	ext, ct, ok = SniffImageExt(png)
	if !ok || ext != "png" || ct != "image/png" {
		t.Fatalf("%q %q %v", ext, ct, ok)
	}
	_, _, ok = SniffImageExt([]byte("not an image"))
	if ok {
		t.Fatal("expected reject")
	}
}

func TestObjectPublicURLAndName(t *testing.T) {
	url := ObjectPublicURL("my-bucket", "photos/a.jpg")
	if url != "https://storage.googleapis.com/my-bucket/photos/a.jpg" {
		t.Fatalf("%s", url)
	}
	name, ok := ObjectNameFromURL("my-bucket", url)
	if !ok || name != "photos/a.jpg" {
		t.Fatalf("%q %v", name, ok)
	}
	_, ok = ObjectNameFromURL("my-bucket", "https://storage.googleapis.com/other/photos/a.jpg")
	if ok {
		t.Fatal("wrong bucket")
	}
}

func TestPutObjectRequiresBucket(t *testing.T) {
	t.Setenv("OBJECT_BUCKET", "")
	_, err := PutObject(t.Context(), "x.jpg", []byte{0xff, 0xd8, 0xff, 0xe0})
	if err != ErrObjectStorageOff {
		t.Fatalf("%v", err)
	}
}

func TestUploadObjectMultipart(t *testing.T) {
	t.Setenv("OBJECT_BUCKET", "test-bucket")
	var sawAuth, sawMultipart bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawAuth = strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ")
		sawMultipart = strings.Contains(r.Header.Get("Content-Type"), "multipart/related")
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	prev := gcsHTTPClient
	gcsHTTPClient = srv.Client()
	t.Cleanup(func() { gcsHTTPClient = prev })

	// uploadObject needs AccessToken; without App Engine this fails before HTTP.
	// Exercise gcsDo + multipart shape via a direct call with a fake token path:
	// replace AccessToken by testing gcsDo on a crafted request.
	req, err := http.NewRequest(http.MethodPost, srv.URL, strings.NewReader("body"))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer tok")
	req.Header.Set("Content-Type", "multipart/related; boundary=x")
	if err := gcsDo(req); err != nil {
		t.Fatal(err)
	}
	if !sawAuth || !sawMultipart {
		t.Fatalf("auth=%v multipart=%v", sawAuth, sawMultipart)
	}
}

func TestDeleteObject404OK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	prev := gcsHTTPClient
	gcsHTTPClient = srv.Client()
	t.Cleanup(func() { gcsHTTPClient = prev })

	req, err := http.NewRequest(http.MethodDelete, srv.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := gcsDo(req); err != nil {
		t.Fatal(err)
	}
}

func useFakeGCS(t *testing.T, handler http.HandlerFunc) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	prevClient, prevBase, prevTok := gcsHTTPClient, gcsAPIBase, gcsAccessToken
	gcsHTTPClient = srv.Client()
	gcsAPIBase = srv.URL
	gcsAccessToken = func(context.Context, ...string) (string, time.Time, error) {
		return "test-token", time.Now().Add(time.Hour), nil
	}
	t.Cleanup(func() {
		gcsHTTPClient = prevClient
		gcsAPIBase = prevBase
		gcsAccessToken = prevTok
	})
}

func TestPutObjectAndDeleteObject(t *testing.T) {
	t.Setenv("OBJECT_BUCKET", "my-bucket")
	var methods []string
	useFakeGCS(t, func(w http.ResponseWriter, r *http.Request) {
		methods = append(methods, r.Method)
		if r.Method == http.MethodPost {
			if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer test-token") {
				t.Fatalf("auth %q", r.Header.Get("Authorization"))
			}
			if !strings.Contains(r.Header.Get("Content-Type"), "multipart/related") {
				t.Fatalf("content-type %q", r.Header.Get("Content-Type"))
			}
			w.WriteHeader(http.StatusOK)
			return
		}
		if r.Method == http.MethodDelete {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})

	jpeg := []byte{0xff, 0xd8, 0xff, 0xe0, 0, 0, 0, 0, 0, 0, 0, 0}
	url, err := PutObject(t.Context(), "photos/a.jpg", jpeg)
	if err != nil {
		t.Fatal(err)
	}
	if url != ObjectPublicURL("my-bucket", "photos/a.jpg") {
		t.Fatalf("url %s", url)
	}
	if err := DeleteObject(t.Context(), url); err != nil {
		t.Fatal(err)
	}
	if len(methods) != 2 || methods[0] != http.MethodPost || methods[1] != http.MethodDelete {
		t.Fatalf("methods %v", methods)
	}
}

func TestPutObjectRejectsBadInput(t *testing.T) {
	t.Setenv("OBJECT_BUCKET", "my-bucket")
	_, err := PutObject(t.Context(), "", []byte{0xff, 0xd8, 0xff, 0xe0})
	if err == nil {
		t.Fatal("empty name")
	}
	_, err = PutObject(t.Context(), "x.bin", []byte("not-an-image"))
	if err != ErrUnsupportedImage {
		t.Fatalf("%v", err)
	}
	if err := DeleteObject(t.Context(), "https://storage.googleapis.com/other/x.jpg"); err == nil {
		t.Fatal("wrong bucket")
	}
}
