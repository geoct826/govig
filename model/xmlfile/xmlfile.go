package xmlfile

import (
	"bytes"
	"context"
	"errors"
	"path/filepath"
	"strings"
	"time"

	"backend/helper"

	"google.golang.org/appengine/v2/datastore"
)

// maxXmlBytes stays under the ~1 MiB Cloud Datastore entity size limit (metadata + fields).
const maxXmlBytes = 900 * 1024

const dbKind = "DBXmlFile"

// XmlFile stores raw XML bytes in Datastore (unindexed blob property).
type XmlFile struct {
	Id        string    `datastore:"Id"`
	Filename  string    `datastore:"Filename"`
	Content   []byte    `datastore:"Content,noindex"`
	CreatedAt time.Time `datastore:"CreatedAt"`
}

// Save validates and persists an XML file. Filename is sanitized to its base name.
func Save(ctx context.Context, filename string, content []byte) (*XmlFile, error) {
	if len(content) == 0 {
		return nil, errors.New("empty file")
	}
	if len(content) > maxXmlBytes {
		return nil, errors.New("file exceeds maximum size for Datastore (900 KiB)")
	}

	base := filepath.Base(strings.TrimSpace(filename))
	if base == "." || base == "" {
		return nil, errors.New("filename required")
	}
	if !strings.HasSuffix(strings.ToLower(base), ".musicxml") {
		return nil, errors.New("filename must end with .musicxml")
	}

	content = bytes.TrimPrefix(content, []byte{0xEF, 0xBB, 0xBF})
	trimmed := bytes.TrimSpace(content)
	if len(trimmed) == 0 {
		return nil, errors.New("empty file after trimming")
	}
	if trimmed[0] != '<' {
		return nil, errors.New("content does not look like XML")
	}

	id := helper.GenerateID()
	rec := &XmlFile{
		Id:        id,
		Filename:  base,
		Content:   content,
		CreatedAt: time.Now().UTC(),
	}
	key := datastore.NewKey(ctx, dbKind, rec.Id, 0, nil)
	if _, err := datastore.Put(ctx, key, rec); err != nil {
		return nil, err
	}
	return rec, nil
}

// GetById loads a stored MusicXML file by its entity id.
func GetById(ctx context.Context, id string) (*XmlFile, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("id required")
	}
	key := datastore.NewKey(ctx, dbKind, id, 0, nil)
	var rec XmlFile
	err := datastore.Get(ctx, key, &rec)
	if err == datastore.ErrNoSuchEntity {
		return nil, errors.New("xml file not found")
	}
	if err != nil {
		return nil, err
	}
	return &rec, nil
}
