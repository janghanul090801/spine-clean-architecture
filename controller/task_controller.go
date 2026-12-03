package controller

import (
	"github.com/NARUBROWN/spine/pkg/api"
	"github.com/NARUBROWN/spine/pkg/httpx"
	"github.com/NARUBROWN/spine/pkg/input"
	"github.com/NARUBROWN/spine/pkg/spine"
	"github.com/janghanul090801/spine-clean-architecture/domain"
	"github.com/janghanul090801/spine-clean-architecture/interceptor"
)

type TaskController struct {
	taskService domain.TaskUseCase
}

func (*TaskController) Constructor(taskService domain.TaskUseCase) *TaskController {
	return &TaskController{
		taskService: taskService,
	}
}

func (tc *TaskController) RegisterRoutes(r *api.Registry) {
	auth := (*interceptor.AuthInterceptor)(nil)
	r.GET("/task", tc.Fetch, api.Interceptors(auth))
	r.POST("/task", tc.Create, api.Interceptors(auth))
}

func (tc *TaskController) Create(ctx spine.Ctx, body input.Body[domain.CreateTaskRequest]) (httpx.Response[domain.SuccessResponse], error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return httpx.Response[domain.SuccessResponse]{}, err
	}

	task := &domain.Task{Title: body.Title}
	if _, err := tc.taskService.Create(ctx.ExecutionContext().Context(), task, userID); err != nil {
		return httpx.Response[domain.SuccessResponse]{}, respondError(err)
	}

	return httpx.Response[domain.SuccessResponse]{
		Body: domain.SuccessResponse{Message: "Task created successfully"},
	}, nil
}

func (tc *TaskController) Fetch(ctx spine.Ctx) (httpx.Response[[]domain.Task], error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return httpx.Response[[]domain.Task]{}, err
	}

	tasks, err := tc.taskService.ListByUserID(ctx.ExecutionContext().Context(), userID)
	if err != nil {
		return httpx.Response[[]domain.Task]{}, respondError(err)
	}

	taskValues := make([]domain.Task, len(tasks))
	for i, task := range tasks {
		taskValues[i] = domain.Task{
			ID:        task.ID,
			Title:     task.Title,
			UserID:    task.UserID,
			CreatedAt: task.CreatedAt,
		}
	}

	return httpx.Response[[]domain.Task]{
		Body: taskValues,
	}, nil
}
