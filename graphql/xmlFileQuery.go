package graphql

import (
	"context"
	"encoding/base64"

	xmlfile "backend/model/xmlfile"
	"backend/service"
)

type XmlFileIdInput struct {
	Id string
}

type xmlFileDetailResolver struct {
	id            string
	filename      string
	contentBase64 string
	createdAt     string
}

func (r *xmlFileDetailResolver) Id() string {
	return r.id
}

func (r *xmlFileDetailResolver) Filename() string {
	return r.filename
}

func (r *xmlFileDetailResolver) ContentBase64() string {
	return r.contentBase64
}

func (r *xmlFileDetailResolver) CreatedAt() string {
	return r.createdAt
}

func (r *Resolver) XmlFile(ctx context.Context, args struct {
	Input XmlFileIdInput
}) (*xmlFileDetailResolver, error) {
	functionName := "XmlFile"
	gaeCtx := service.GetGAEContext(ctx)
	tranID := service.GetTranID(ctx)

	c := service.ContextDetail{
		Ctx:          gaeCtx,
		FunctionName: functionName,
		TranID:       tranID,
	}

	service.Logger(&c, "entered")

	rec, err := xmlfile.GetById(c.Ctx, args.Input.Id)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, err
	}

	return &xmlFileDetailResolver{
		id:            rec.Id,
		filename:      rec.Filename,
		contentBase64: base64.StdEncoding.EncodeToString(rec.Content),
		createdAt:     rec.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}, nil
}
