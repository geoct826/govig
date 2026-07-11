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

const maxXmlBytes = 900 * 1024

const maxThumbnailBytes = 100 * 1024

const dbKind = "DBXmlFile"

// XmlFile stores raw XML bytes in Datastore (unindexed blob property).
type XmlFile struct {
	Id        string    `datastore:"Id"`
	Filename  string    `datastore:"Filename"`
	Content   []byte    `datastore:"Content,noindex"`
	ContentSize int32   `datastore:"ContentSize"`
	Thumbnail   []byte    `datastore:"Thumbnail,noindex"`
	ThumbnailSize int32   `datastore:"ThumbnailSize"`
	CreatedAt time.Time `datastore:"CreatedAt"`
	UpdatedAt time.Time `datastore:"UpdatedAt"`
}

func Save(ctx context.Context, inputId *string, filename string, content []byte, thumbnail []byte) (*XmlFile, error) {

	var err error

	content, err = validateMusicXml(content)
	if err != nil {
		return nil, err
	}

	if thumbnail != nil {
	thumbnail, err = validateThumbnail(thumbnail)
		if err != nil {
			return nil, err
		}
	}
	
	basefilename := filepath.Base(strings.TrimSpace(filename))
	if basefilename == "." || basefilename == "" {
		return nil, errors.New("filename required")
	}
	
	if !strings.HasSuffix(strings.ToLower(basefilename), ".musicxml") {
		return nil, errors.New("filename must end with .musicxml")
	}

	var createdAt time.Time
	var id string

	if inputId == nil {
		id = helper.GenerateID()
		createdAt = time.Now().UTC()
	} else {
		rec, err := GetById(ctx, *inputId)
		if err != nil {
			return nil, errors.New("failed to get xml file by id: " + *inputId)
		}
		if rec != nil {
			id = rec.Id
			createdAt = rec.CreatedAt
		}
	}

	rec := &XmlFile{
		Id:        id,
		Filename:  basefilename,
		Content:   content,
		ContentSize: int32(len(content)),
		Thumbnail: thumbnail,
		ThumbnailSize: int32(len(thumbnail)),
		UpdatedAt: time.Now().UTC(),
		CreatedAt: createdAt,
		
	}
	key := datastore.NewKey(ctx, dbKind, rec.Id, 0, nil)
	if _, err := datastore.Put(ctx, key, rec); err != nil {
		return nil, err
	}
	return rec, nil
}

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

func validateMusicXml(content []byte) ([]byte, error) {

	if len(content) == 0 {
		return nil, errors.New("music xml content required")
	}
	content = bytes.TrimPrefix(content, []byte{0xEF, 0xBB, 0xBF})
	content = bytes.TrimSpace(content)

	if len(content) == 0 {
		return nil, errors.New("music xml content required")
	}

	if content[0] != '<' {
		return nil, errors.New("file does not look like XML")
	}

	if len(content) > maxXmlBytes {
		return nil, errors.New("file exceeds maximum size for Datastore (900 KiB)")
	}
	return content, nil
}

func validateThumbnail(thumbnail []byte) ([]byte, error) {

	if len(thumbnail) == 0 {
		return nil, errors.New("thumbnail required")
	}

	thumbnail = bytes.TrimPrefix(thumbnail, []byte{0xEF, 0xBB, 0xBF})
	thumbnail = bytes.TrimSpace(thumbnail)

	if len(thumbnail) == 0 {
		return nil, errors.New("thumbnail required")
	}

	if len(thumbnail) > maxThumbnailBytes {
		return nil, errors.New("thumbnail exceeds maximum size (100 KiB)")
	}

	if !bytes.Contains(thumbnail, []byte("<svg")) {
		return nil, errors.New("thumbnail does not look like SVG")
	}
	return thumbnail, nil
}
