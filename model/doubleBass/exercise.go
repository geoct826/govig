package doublebass

import (
	"context"
	"errors"

	"backend/helper"

	"google.golang.org/appengine/v2/datastore"
)

type Exercise struct {
	Id          string `datastore:"Id"`
	ParentId    string `datastore:"ParentId"`
	Title       string `datastore:"Title"`
	Description string `datastore:"Description"`
	Level       string `datastore:"Level"`
	Notes       string `datastore:"Notes"`
	XmlId       string `datastore:"XmlId"`
}

func ExerciseSave(ctx context.Context, exercise *Exercise) (string, error) {
	dbKind := "DBExercise"

	if exercise.Id == "" {
		exercise.Id = helper.GenerateID()
	}

	key := datastore.NewKey(ctx, dbKind, exercise.Id, 0, nil)

	if _, err := datastore.Put(ctx, key, exercise); err != nil {
		return "", err
	}

	return exercise.Id, nil
}

func ExerciseGetById(ctx context.Context, exerciseId string) (*Exercise, error) {
	dbKind := "DBExercise"
	q := datastore.NewQuery(dbKind).Filter("Id =", exerciseId)

	var exercises []*Exercise
	_, err := q.GetAll(ctx, &exercises)
	if err != nil {
		return nil, err
	}

	if len(exercises) == 0 {
		return nil, errors.New(exerciseId + " exercise not found")
	}

	return exercises[0], nil
}

func ExerciseGetAll(ctx context.Context) ([]*Exercise, error) {
	dbKind := "DBExercise"
	q := datastore.NewQuery(dbKind)

	var exercises []*Exercise
	_, err := q.GetAll(ctx, &exercises)
	if err != nil {
		return nil, err
	}

	return exercises, nil
}
