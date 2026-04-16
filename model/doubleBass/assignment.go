package doublebass

import (
	"context"

	"backend/helper"

	"google.golang.org/appengine/v2/datastore"
)

type Assignment struct {
	Id         string `datastore:"Id"`
	ExerciseId string `datastore:"ExerciseId"`
	CategoryId string `datastore:"CategoryId"`
}

func AssignmentSave(ctx context.Context, assignment *Assignment) (string, error) {
	dbKind := "DBAssignment"

	id := helper.FNVHash(assignment.CategoryId + "." + assignment.ExerciseId)

	assignment.Id = id

	key := datastore.NewKey(ctx, dbKind, assignment.Id, 0, nil)

	if _, err := datastore.Put(ctx, key, assignment); err != nil {
		return "", err
	}

	return assignment.Id, nil
}

func CategoryIdsGetByExerciseId(ctx context.Context, exerciseId string) ([]string, error) {
	dbKind := "DBAssignment"
	q := datastore.NewQuery(dbKind).Filter("ExerciseId =", exerciseId)

	var Assignments []*Assignment
	_, err := q.GetAll(ctx, &Assignments)
	if err != nil {
		return nil, err
	}

	if len(Assignments) == 0 {
		return nil, nil
	}

	var categoryIds []string
	for _, assignment := range Assignments {
		categoryIds = append(categoryIds, assignment.CategoryId)
	}
	return categoryIds, nil
}

func ExerciesIdsGetByCategoryId(ctx context.Context, categoryId string) ([]string, error) {
	dbKind := "DBAssignment"
	q := datastore.NewQuery(dbKind).Filter("CategoryId =", categoryId)

	var Assignments []*Assignment
	_, err := q.GetAll(ctx, &Assignments)
	if err != nil {
		return nil, err
	}

	if len(Assignments) == 0 {
		return nil, nil
	}

	var exerciseIds []string
	for _, assignment := range Assignments {
		exerciseIds = append(exerciseIds, assignment.ExerciseId)
	}
	return exerciseIds, nil
}
