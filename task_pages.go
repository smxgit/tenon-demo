package main

// The tasks pages: written by tenon gen resource, yours to change.

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"uuid"

	"github.com/smxgit/tenon/data"
	"github.com/smxgit/tenon/web"
)

// TaskPages are the HTML pages of tasks, in templates/tasks.html.
// Forms work without JavaScript: a change answers with a redirect, a form
// with errors is shown again with status 422.
//
//tenon:controller /tasks
type TaskPages struct{ repo TaskRepo }

// TaskForm is a submitted form: text, checked by input.
type TaskForm struct {
	ID    uuid.UUID `path:"id"`
	Title string    `form:"title"`
	Done  bool      `form:"done"`
}

// taskPage feeds the templates.
type taskPage struct {
	Items  []Task
	Next   int // the next page, 0 when there is none
	Form   TaskForm
	Errors map[string]string
}

// taskForm fills a form with an entity.
func taskForm(e Task) TaskForm {
	f := TaskForm{ID: e.ID}
	f.Title = e.Title
	f.Done = e.Done
	return f
}

// input reads the form into the API's input, and returns the problems of
// its fields.
func (f TaskForm) input() (TaskInput, map[string]string) {
	in := TaskInput{ID: f.ID}
	problems := map[string]string{}
	in.Title = strings.TrimSpace(f.Title)
	in.Done = f.Done
	if err := in.Validate(); err != nil {
		e, ok := errors.AsType[*web.Error](err)
		if !ok {
			e = web.Invalid(map[string]string{"": err.Error()})
		}
		for field, problem := range e.Fields {
			if _, set := problems[field]; !set {
				problems[field] = problem
			}
		}
	}
	return in, problems
}

// Index lists tasks, newest first, with the form of a new one.
//
//tenon:get /
func (p *TaskPages) Index(ctx context.Context, in TaskPageInput) (web.View, error) {
	return p.index(ctx, in.Page, TaskForm{}, nil)
}

func (p *TaskPages) index(ctx context.Context, page int, f TaskForm, problems map[string]string) (web.View, error) {
	s, err := p.repo.FindAllByOrderByCreatedAtDescIDDesc(ctx, data.Page{Number: page})
	if err != nil {
		return nil, err
	}
	d := taskPage{Items: s.Items, Form: f, Errors: problems}
	if s.HasNext {
		d.Next = page + 1
	}
	v := web.Template(templates, "tasks_index", d)
	if len(problems) > 0 {
		return web.WithStatus(v, http.StatusUnprocessableEntity), nil
	}
	return v, nil
}

// Create adds a task.
//
//tenon:post /
func (p *TaskPages) Create(ctx context.Context, f TaskForm) (web.View, error) {
	in, problems := f.input()
	if len(problems) > 0 {
		return p.index(ctx, 0, f, problems)
	}
	var e Task
	in.apply(&e)
	if err := p.repo.Insert(ctx, &e); err != nil {
		return nil, err
	}
	return web.Redirect("/tasks"), nil
}

// Edit shows the form of a task.
//
//tenon:get /{id}/edit
func (p *TaskPages) Edit(ctx context.Context, in TaskID) (web.View, error) {
	e, err := p.repo.FindByID(ctx, in.ID)
	if err != nil {
		return nil, err
	}
	return web.Template(templates, "tasks_edit", taskPage{Form: taskForm(e)}), nil
}

// Update saves the form of a task.
//
//tenon:post /{id}
func (p *TaskPages) Update(ctx context.Context, f TaskForm) (web.View, error) {
	in, problems := f.input()
	if len(problems) > 0 {
		v := web.Template(templates, "tasks_edit", taskPage{Form: f, Errors: problems})
		return web.WithStatus(v, http.StatusUnprocessableEntity), nil
	}
	e, err := p.repo.FindByID(ctx, f.ID)
	if err != nil {
		return nil, err
	}
	in.apply(&e)
	if err := p.repo.Update(ctx, &e); err != nil {
		return nil, err
	}
	return web.Redirect("/tasks"), nil
}

// Delete removes a task.
//
//tenon:post /{id}/delete
func (p *TaskPages) Delete(ctx context.Context, in TaskID) (web.View, error) {
	if err := p.repo.DeleteByID(ctx, in.ID); err != nil {
		return nil, err
	}
	return web.Redirect("/tasks"), nil
}
