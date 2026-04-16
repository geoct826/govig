package graphql

import (
	"context"
	"errors"
	"strings"

	"backend/helper"
	doublebass "backend/model/doubleBass"
	"backend/service"
)

type DoubleBassExerciseInput struct {
	Id             string
	ParentId       string
	Title          string
	Description    string
	Level          string
	Notes          string
	XmlId          string
	CategorySlug   string
	InstrumentSlug string
}

func (r *Resolver) DoubleBassExerciseUpsert(ctx context.Context, args struct {
	Input DoubleBassExerciseInput
}) (*doubleBassExerciseDetailResolver, error) {
	functionName := "DoubleBassExerciseCreate"
	gaeCtx := service.GetGAEContext(ctx)
	tranID := service.GetTranID(ctx)

	c := service.ContextDetail{
		Ctx:          gaeCtx,
		FunctionName: functionName,
		TranID:       tranID,
	}

	service.Logger(&c, "entered")

	exercise := &doublebass.Exercise{
		Id:          args.Input.Id,
		ParentId:    args.Input.ParentId,
		Title:       args.Input.Title,
		Description: args.Input.Description,
		Level:       args.Input.Level,
		Notes:       args.Input.Notes,
		XmlId:       args.Input.XmlId,
	}

	id, err := doublebass.ExerciseSave(c.Ctx, exercise)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, err
	}

	service.Logger(&c, "created exercise with slug: "+id)

	catSlug := strings.TrimSpace(args.Input.CategorySlug)
	instSlug := strings.TrimSpace(args.Input.InstrumentSlug)

	var categoryIds []string

	if catSlug != "" || instSlug != "" {
		if catSlug == "" || instSlug == "" {
			return nil, errors.New(
				"categorySlug and instrumentSlug must both be set or both omitted",
			)
		}
		categoryId := helper.FNVHash(instSlug + "." + catSlug)
		if _, err := doublebass.CategoryGetById(c.Ctx, categoryId); err != nil {
			service.Logger(&c, err.Error())
			return nil, errors.New("category not found for given slugs")
		}
		assignment := &doublebass.Assignment{
			ExerciseId: exercise.Id,
			CategoryId: categoryId,
		}
		if _, err := doublebass.AssignmentSave(c.Ctx, assignment); err != nil {
			service.Logger(&c, err.Error())
			return nil, err
		}
		categoryIds, err = doublebass.CategoryIdsGetByExerciseId(c.Ctx, exercise.Id)
		if err != nil {
			service.Logger(&c, err.Error())
			return nil, err
		}
	} else {
		categoryIds = []string{}
	}

	return &doubleBassExerciseDetailResolver{
		id:          exercise.Id,
		parentId:    exercise.ParentId,
		title:       exercise.Title,
		description: exercise.Description,
		level:       exercise.Level,
		notes:       exercise.Notes,
		xmlId:       exercise.XmlId,
		categoryIds: categoryIds,
	}, nil
}
