package graphql

import (
	"backend/helper"
	doublebass "backend/model/doubleBass"
	"backend/service"
	"context"
	"errors"
)

type DoubleBassAssignmentInput struct {
	ExerciseId     string
	CategoryId     string
	CategorySlug   string
	InstrumentSlug string
}

func (r *Resolver) DoubleBassAssignmentUpsert(ctx context.Context, args struct {
	Input DoubleBassAssignmentInput
}) (*doubleBassExerciseDetailResolver, error) {
	functionName := "DoubleBassAssignmentCreate"
	gaeCtx := service.GetGAEContext(ctx)
	tranID := service.GetTranID(ctx)

	c := service.ContextDetail{
		Ctx:          gaeCtx,
		FunctionName: functionName,
		TranID:       tranID,
	}

	service.Logger(&c, "entered")

	if args.Input.CategoryId == "" {
		args.Input.CategoryId = helper.FNVHash(args.Input.InstrumentSlug + "." + args.Input.CategorySlug)
		service.Logger(&c, "category id: "+args.Input.CategoryId)
	}

	assignment := &doublebass.Assignment{
		ExerciseId: args.Input.ExerciseId,
		CategoryId: args.Input.CategoryId,
	}

	exercise, err := doublebass.ExerciseGetById(c.Ctx, args.Input.ExerciseId)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, errors.New("Error. Exercise not found")
	}

	_, err = doublebass.CategoryGetById(c.Ctx, args.Input.CategoryId)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, errors.New("Error. Category not found")
	}

	id, err := doublebass.AssignmentSave(c.Ctx, assignment)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, errors.New("Error. Failed to save assignment")
	}
	service.Logger(&c, "created assignment with id: "+id)

	categoryIds, err := doublebass.CategoryIdsGetByExerciseId(c.Ctx, exercise.Id)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, errors.New("Error. Failed to get category ids")
	}

	categoryIds = append(categoryIds, args.Input.CategoryId)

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
