package graphql

import (
	"context"
	"encoding/base64"

	xmlfile "backend/model/xmlfile"
	"backend/service"
)

type XmlFileUploadInput struct {
	Id                 *string `json:"id,omitempty"`
	Filename           string `json:"filename"`
	ContentBase64      string `json:"contentBase64"`
	ThumbnailSvgBase64 *string `json:"thumbnailSvgBase64,omitempty"`
}

func (r *Resolver) XmlFileUpload(ctx context.Context, args struct {
	Input XmlFileUploadInput
}) (*xmlFileDetailResolver, error) {
	functionName := "XmlFileUpload"
	gaeCtx := service.GetGAEContext(ctx)
	tranID := service.GetTranID(ctx)

	c := service.ContextDetail{
		Ctx:          gaeCtx,
		FunctionName: functionName,
		TranID:       tranID,
	}

	service.Logger(&c, "entered")

	raw, err := base64.StdEncoding.DecodeString(args.Input.ContentBase64)
	if err != nil {
		service.Logger(&c, "base64 decode: "+err.Error())
		return nil, err
	}

	rawThumbnail := []byte{}

	if args.Input.ThumbnailSvgBase64 != nil && *args.Input.ThumbnailSvgBase64 != "" {
		rawThumbnail, err = base64.StdEncoding.DecodeString(*args.Input.ThumbnailSvgBase64)
	if err != nil {
			service.Logger(&c, "thumbnail base64 decode: "+err.Error())
			return nil, err
		}
	} else {
		rawThumbnail = nil
	}
	
	saved, err := xmlfile.Save(c.Ctx, args.Input.Id, args.Input.Filename, raw, rawThumbnail)
	if err != nil {
		service.Logger(&c, err.Error())	
		return nil, err
	}

	service.Logger(&c, "saved xml file id="+saved.Id)

	return &xmlFileDetailResolver{
		id:                 saved.Id,
		filename:           saved.Filename,
		contentBase64:      base64.StdEncoding.EncodeToString(saved.Content),
		contentBytesSize:   saved.ContentSize,
		thumbnailSvgBase64: base64.StdEncoding.EncodeToString(saved.Thumbnail),
		thumbnailBytesSize: saved.ThumbnailSize,
		createdAt:          saved.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		updatedAt:          saved.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}, nil
}

