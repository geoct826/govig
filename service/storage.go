package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"strings"
	"time"

	"google.golang.org/appengine/v2"
)

const (
	gcsScope    = "https://www.googleapis.com/auth/devstorage.read_write"
	objectCache = "public,max-age=31536000"
	gcsHost     = "https://storage.googleapis.com/"
)

// gcsAPIBase is the GCS JSON API origin (tests point it at httptest).
var gcsAPIBase = "https://storage.googleapis.com"

// gcsAccessToken fetches an App Engine access token (tests replace it).
var gcsAccessToken = func(ctx context.Context, scopes ...string) (string, time.Time, error) {
	return appengine.AccessToken(ctx, scopes...)
}

// ErrObjectStorageOff means OBJECT_BUCKET is empty.
var ErrObjectStorageOff = errors.New("object storage is not configured")

// ErrUnsupportedImage means the bytes are not JPEG, PNG, WebP, or GIF.
var ErrUnsupportedImage = errors.New("file must be a jpeg, png, webp, or gif")

func objectBucket() string {
	return strings.TrimSpace(os.Getenv("OBJECT_BUCKET"))
}

// SniffImageExt returns jpg/png/webp/gif from content sniffing.
func SniffImageExt(data []byte) (ext string, contentType string, ok bool) {
	ct := http.DetectContentType(data)
	base, _, _ := strings.Cut(ct, ";")
	switch strings.ToLower(strings.TrimSpace(base)) {
	case "image/jpeg":
		return "jpg", "image/jpeg", true
	case "image/png":
		return "png", "image/png", true
	case "image/webp":
		return "webp", "image/webp", true
	case "image/gif":
		return "gif", "image/gif", true
	default:
		return "", "", false
	}
}

// ObjectPublicURL builds the storage.googleapis.com URL for a bucket object.
func ObjectPublicURL(bucket, name string) string {
	return gcsHost + bucket + "/" + strings.TrimPrefix(name, "/")
}

// ObjectNameFromURL returns the object name when src is in the given bucket.
func ObjectNameFromURL(bucket, src string) (string, bool) {
	bucket = strings.TrimSpace(bucket)
	if bucket == "" {
		return "", false
	}
	prefix := ObjectPublicURL(bucket, "")
	if !strings.HasPrefix(src, prefix) {
		return "", false
	}
	name := strings.TrimPrefix(src, prefix)
	if i := strings.IndexByte(name, '?'); i >= 0 {
		name = name[:i]
	}
	name = strings.Trim(name, "/")
	if name == "" {
		return "", false
	}
	return name, true
}

// PutObject stores bytes under name (caller-supplied; client filenames ignored).
// Sniffs JPEG/PNG/WebP/GIF. Returns the public URL.
func PutObject(ctx context.Context, name string, data []byte) (string, error) {
	bucket := objectBucket()
	if bucket == "" {
		return "", ErrObjectStorageOff
	}
	name = strings.Trim(strings.TrimSpace(name), "/")
	if name == "" {
		return "", errors.New("object name is required")
	}
	_, contentType, ok := SniffImageExt(data)
	if !ok {
		return "", ErrUnsupportedImage
	}
	if err := uploadObject(ctx, bucket, name, contentType, data); err != nil {
		return "", err
	}
	return ObjectPublicURL(bucket, name), nil
}

// DeleteObject removes the object at a public URL in OBJECT_BUCKET. 404 is success.
func DeleteObject(ctx context.Context, src string) error {
	bucket := objectBucket()
	if bucket == "" {
		return ErrObjectStorageOff
	}
	name, ok := ObjectNameFromURL(bucket, src)
	if !ok {
		return errors.New("url is not in the configured bucket")
	}
	return deleteObject(ctx, bucket, name)
}

var gcsHTTPClient = http.DefaultClient

func uploadObject(ctx context.Context, bucket, name, contentType string, data []byte) error {
	token, _, err := gcsAccessToken(ctx, gcsScope)
	if err != nil {
		return err
	}
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	metaHeader := textproto.MIMEHeader{}
	metaHeader.Set("Content-Type", "application/json; charset=UTF-8")
	metaPart, err := mw.CreatePart(metaHeader)
	if err != nil {
		return err
	}
	meta, err := json.Marshal(map[string]string{
		"name":         name,
		"cacheControl": objectCache,
	})
	if err != nil {
		return err
	}
	if _, err := metaPart.Write(meta); err != nil {
		return err
	}
	fileHeader := textproto.MIMEHeader{}
	fileHeader.Set("Content-Type", contentType)
	filePart, err := mw.CreatePart(fileHeader)
	if err != nil {
		return err
	}
	if _, err := filePart.Write(data); err != nil {
		return err
	}
	if err := mw.Close(); err != nil {
		return err
	}

	endpoint := strings.TrimRight(gcsAPIBase, "/") + "/upload/storage/v1/b/" + url.PathEscape(bucket) + "/o?uploadType=multipart"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "multipart/related; boundary="+mw.Boundary())
	return gcsDo(req)
}

func deleteObject(ctx context.Context, bucket, name string) error {
	token, _, err := gcsAccessToken(ctx, gcsScope)
	if err != nil {
		return err
	}
	endpoint := strings.TrimRight(gcsAPIBase, "/") + "/storage/v1/b/" + url.PathEscape(bucket) + "/o/" + url.PathEscape(name)
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	return gcsDo(req)
}

func gcsDo(req *http.Request) error {
	resp, err := gcsHTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound && req.Method == http.MethodDelete {
		return nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("gcs status %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
	return nil
}
