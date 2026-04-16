package graphql

import (
	"context"
	"encoding/base64"

	xmlfile "backend/model/xmlfile"
	"backend/service"
)

type XmlFileUploadInput struct {
	Filename      string
	ContentBase64 string
}

type xmlFileUploadDetailResolver struct {
	id        string
	filename  string
	byteSize  int32
	createdAt string
}

func (r *xmlFileUploadDetailResolver) Id() string {
	return r.id
}

func (r *xmlFileUploadDetailResolver) Filename() string {
	return r.filename
}

func (r *xmlFileUploadDetailResolver) ByteSize() int32 {
	return r.byteSize
}

func (r *xmlFileUploadDetailResolver) CreatedAt() string {
	return r.createdAt
}

func (r *Resolver) XmlFileUpload(ctx context.Context, args struct {
	Input XmlFileUploadInput
}) (*xmlFileUploadDetailResolver, error) {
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

	saved, err := xmlfile.Save(c.Ctx, args.Input.Filename, raw)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, err
	}

	service.Logger(&c, "saved xml file id="+saved.Id)

	return &xmlFileUploadDetailResolver{
		id:        saved.Id,
		filename:  saved.Filename,
		byteSize:  int32(len(saved.Content)),
		createdAt: saved.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}, nil
}
