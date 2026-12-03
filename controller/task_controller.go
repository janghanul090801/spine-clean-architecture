package controller

import (
	"github.com/NARUBROWN/spine/pkg/api"
	"github.com/NARUBROWN/spine/pkg/httpx"
	"github.com/NARUBROWN/spine/pkg/input"
	spinectx "github.com/NARUBROWN/spine/pkg/spine"
	"github.com/janghanul090801/spine-clean-architecture/domain"
	"github.com/janghanul090801/spine-clean-architecture/interceptor"
)

type TaskController struct {
	taskUseCase domain.TaskUseCase
}

func (*TaskController) Constructor(usecase domain.TaskUseCase) *TaskController {
	return &TaskController{
		taskUseCase: usecase,
	}
}

func (tc *TaskController) RegisterRoutes(r *api.Registry) {
	auth := (*interceptor.AuthInterceptor)(nil)
	r.GET("/task", tc.Fetch, api.Interceptors(auth))
	r.POST("/task", tc.Create, api.Interceptors(auth))
}

func (tc *TaskController) Create(ctx spinectx.Ctx, body input.Body[domain.CreateTaskRequest]) (httpx.Response[domain.SuccessResponse], error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return httpx.Response[domain.SuccessResponse]{}, err
	}

	task := &domain.Task{Title: body.Title}
	if _, err := tc.taskUseCase.Create(ctx.ExecutionContext().Context(), task, userID); err != nil {
		return httpx.Response[domain.SuccessResponse]{}, respondError(err)
	}

	return httpx.Response[domain.SuccessResponse]{
		Body: domain.SuccessResponse{Message: "Task created successfully"},
	}, nil
}

func (tc *TaskController) Fetch(ctx spinectx.Ctx) (httpx.Response[[]domain.Task], error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return httpx.Response[[]domain.Task]{}, err
	}

	tasks, err := tc.taskUseCase.ListByUserID(ctx.ExecutionContext().Context(), userID)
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
