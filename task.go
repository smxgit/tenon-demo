package main

// Tasks: written by tenon gen resource, yours to change.

import (
	"context"
	"time"
	"uuid"

	"github.com/smxgit/tenon"
	"github.com/smxgit/tenon/data"
	"github.com/smxgit/tenon/web"
)

// Task is a row of table tasks, and the JSON of the API.
type Task struct {
	ID        uuid.UUID `json:"id" db:",pk"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at" db:",created"`
	UpdatedAt time.Time `json:"updated_at" db:",updated"`
}

// TaskRepo is table tasks. tenon generate writes NewTaskRepo;
// add methods such as FindBy…(ctx, …) and their queries follow their names.
//
//tenon:repository tasks
type TaskRepo interface {
	data.CRUD[Task, uuid.UUID]
	FindAllByOrderByCreatedAtDescIDDesc(ctx context.Context, p data.Page) (data.Slice[Task], error)
}

// mountTasks adds the tasks API and pages to the application; wire calls it.
func mountTasks(a *tenon.App, db *data.DB) {
	repo := NewTaskRepo(db)
	a.Mount(&TaskAPI{repo: repo})
	a.Mount(&TaskPages{repo: repo})
}

// TaskID is the id in the path.
type TaskID struct {
	ID uuid.UUID `path:"id"`
}

// TaskInput is the JSON body of create and update requests, with the
// id when the route has one. tenon generate writes its Bind and Validate.
type TaskInput struct {
	ID    uuid.UUID `path:"id"`
	Title string    `json:"title" validate:"required,max=255"`
	Done  bool      `json:"done"`
}

// apply copies the input into an entity.
func (in *TaskInput) apply(e *Task) {
	e.Title = in.Title
	e.Done = in.Done
}

// TaskPageInput chooses a page of a list.
type TaskPageInput struct {
	Page int `query:"page" validate:"min=0"`
	Size int `query:"size" default:"20" validate:"min=1,max=100"`
}

// TaskAPI is the JSON API of tasks. A missing row answers 404.
//
//tenon:controller /api/tasks
type TaskAPI struct{ repo TaskRepo }

// List returns a page of tasks, newest first.
//
//tenon:get /
func (c *TaskAPI) List(ctx context.Context, in TaskPageInput) (data.Slice[Task], error) {
	return c.repo.FindAllByOrderByCreatedAtDescIDDesc(ctx, data.Page{Number: in.Page, Size: in.Size})
}

// Get returns one task.
//
//tenon:get /{id}
func (c *TaskAPI) Get(ctx context.Context, in TaskID) (Task, error) {
	return c.repo.FindByID(ctx, in.ID)
}

// Create adds a task and answers 201.
//
//tenon:post /
func (c *TaskAPI) Create(ctx context.Context, in TaskInput) (web.Created[Task], error) {
	var e Task
	in.apply(&e)
	err := c.repo.Insert(ctx, &e)
	return web.Created[Task]{Value: e}, err
}

// Update replaces a task.
//
//tenon:put /{id}
func (c *TaskAPI) Update(ctx context.Context, in TaskInput) (Task, error) {
	e, err := c.repo.FindByID(ctx, in.ID)
	if err != nil {
		return Task{}, err
	}
	in.apply(&e)
	return e, c.repo.Update(ctx, &e)
}

// Delete removes a task and answers 204.
//
//tenon:delete /{id}
func (c *TaskAPI) Delete(ctx context.Context, in TaskID) (web.NoContent, error) {
	return web.NoContent{}, c.repo.DeleteByID(ctx, in.ID)
}
