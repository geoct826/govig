package graphql

import (
	"context"

	"backend/helper"
	doublebass "backend/model/doubleBass"
	"backend/service"
)

type CategoryInput struct {
	CategorySlug   string
	InstrumentSlug string
}

func (r *Resolver) DoubleBassExercises(ctx context.Context) (*[]*doubleBassExerciseDetailResolver, error) {
	functionName := "DoubleBassExercises"
	gaeCtx := service.GetGAEContext(ctx)
	tranID := service.GetTranID(ctx)

	c := service.ContextDetail{
		Ctx:          gaeCtx,
		FunctionName: functionName,
		TranID:       tranID,
	}

	service.Logger(&c, "entered")

	exercises, err := doublebass.ExerciseGetAll(c.Ctx)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, err
	}

	resolvers := make([]*doubleBassExerciseDetailResolver, len(exercises))
	for i, exercise := range exercises {
		resolvers[i] = &doubleBassExerciseDetailResolver{
			id:          exercise.Id,
			parentId:    exercise.ParentId,
			title:       exercise.Title,
			description: exercise.Description,
			level:       exercise.Level,
			notes:       exercise.Notes,
			xmlId:       exercise.XmlId,
		}
	}

	return &resolvers, nil
}

func (r *Resolver) DoubleBassExerciseByCategory(ctx context.Context, args struct {
	Input CategoryInput
}) (*[]*doubleBassExerciseDetailResolver, error) {
	functionName := "DoubleBassExerciseByCategory"
	gaeCtx := service.GetGAEContext(ctx)
	tranID := service.GetTranID(ctx)

	c := service.ContextDetail{
		Ctx:          gaeCtx,
		FunctionName: functionName,
		TranID:       tranID,
	}

	service.Logger(&c, "entered")

	categoryId := helper.FNVHash(args.Input.InstrumentSlug + "." + args.Input.CategorySlug)

	exerciseIds, err := doublebass.ExerciesIdsGetByCategoryId(c.Ctx, categoryId)
	if err != nil {
		service.Logger(&c, err.Error())
		return nil, err
	}

	if len(exerciseIds) == 0 {
		return nil, nil
	}

	resolvers := make([]*doubleBassExerciseDetailResolver, len(exerciseIds))

	for i, exerciseId := range exerciseIds {
		exercise, err := doublebass.ExerciseGetById(c.Ctx, exerciseId)
		if err != nil {
			service.Logger(&c, err.Error())
			return nil, err
		}
		resolvers[i] = &doubleBassExerciseDetailResolver{
			id:          exercise.Id,
			parentId:    exercise.ParentId,
			title:       exercise.Title,
			description: exercise.Description,
			level:       exercise.Level,
			notes:       exercise.Notes,
			xmlId:       exercise.XmlId,
		}
		resolvers[i].categoryIds = append(resolvers[i].categoryIds, categoryId)
	}

	return &resolvers, nil
}

type doubleBassExerciseDetailResolver struct {
	id          string
	parentId    string
	title       string
	description string
	level       string
	notes       string
	xmlId       string
	categoryIds []string
}

func (r *doubleBassExerciseDetailResolver) Id() string {
	return r.id
}

func (r *doubleBassExerciseDetailResolver) ParentId() string {
	return r.parentId
}

func (r *doubleBassExerciseDetailResolver) Title() string {
	return r.title
}

func (r *doubleBassExerciseDetailResolver) Description() string {
	return r.description
}

func (r *doubleBassExerciseDetailResolver) Level() string {
	return r.level
}

func (r *doubleBassExerciseDetailResolver) Notes() string {
	return r.notes
}

func (r *doubleBassExerciseDetailResolver) XmlId() string {
	return r.xmlId
}

func (r *doubleBassExerciseDetailResolver) Categories() []string {
	return r.categoryIds
}
