package usecase

import (
	"context"
	"time"

	"github.com/janghanul090801/spine-clean-architecture/domain"
)

type TaskUseCase struct {
	taskRepository domain.TaskRepository
	contextTimeout time.Duration
}

func NewTaskUseCase(taskRepository domain.TaskRepository, timeout time.Duration) domain.TaskUseCase {
	return &TaskUseCase{
		taskRepository: taskRepository,
		contextTimeout: timeout,
	}
}

func (*TaskUseCase) Constructor(taskRepository domain.TaskRepository, timeout time.Duration) domain.TaskUseCase {
	return &TaskUseCase{
		taskRepository: taskRepository,
		contextTimeout: timeout,
	}
}

func (tu *TaskUseCase) Create(c context.Context, task *domain.Task, userID *domain.ID) (*domain.Task, error) {
	ctx, cancel := context.WithTimeout(c, tu.contextTimeout)
	defer cancel()
	task.UserID = *userID

	t, err := tu.taskRepository.Create(ctx, task)
	if err != nil {
		return nil, domain.NewInternalServerError(err)
	}

	return t, nil
}

func (tu *TaskUseCase) ListByUserID(c context.Context, userID *domain.ID) ([]*domain.Task, error) {
	ctx, cancel := context.WithTimeout(c, tu.contextTimeout)
	defer cancel()
	tasks, err := tu.taskRepository.FindAllByUserID(ctx, userID)
	if err != nil {
		return nil, domain.NewInternalServerError(err)
	}

	return tasks, nil
}
