package usecase_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/janghanul090801/spine-clean-architecture/domain"
	"github.com/janghanul090801/spine-clean-architecture/domain/mocks"
	"github.com/janghanul090801/spine-clean-architecture/usecase"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const testContextTimeout = 2 * time.Second

func TestTaskUseCaseListByUserID(t *testing.T) {
	userID := domain.NewID()

	t.Run("success", func(t *testing.T) {
		task := &domain.Task{
			ID:     domain.NewID(),
			Title:  "Test Title",
			UserID: userID,
		}

		repository := mocks.NewTaskRepository(t)
		repository.
			On("FindAllByUserID", mock.Anything, &userID).
			Return([]*domain.Task{task}, nil).
			Once()

		taskUseCase := usecase.NewTaskUseCase(repository, testContextTimeout)

		tasks, err := taskUseCase.ListByUserID(context.Background(), &userID)

		require.NoError(t, err)
		require.Len(t, tasks, 1)
		assert.Equal(t, task, tasks[0])
	})

	t.Run("repository error", func(t *testing.T) {
		repository := mocks.NewTaskRepository(t)
		repository.
			On("FindAllByUserID", mock.Anything, &userID).
			Return(nil, errors.New("unexpected")).
			Once()

		taskUseCase := usecase.NewTaskUseCase(repository, testContextTimeout)

		tasks, err := taskUseCase.ListByUserID(context.Background(), &userID)

		assert.Nil(t, tasks)
		require.Error(t, err)

		var domainErr *domain.Error
		require.ErrorAs(t, err, &domainErr)
		assert.Equal(t, http.StatusInternalServerError, domainErr.StatusCode)
	})
}

func TestTaskUseCaseCreate(t *testing.T) {
	userID := domain.NewID()

	t.Run("success", func(t *testing.T) {
		task := &domain.Task{
			ID:    domain.NewID(),
			Title: "Test Title",
		}

		repository := mocks.NewTaskRepository(t)
		repository.
			On("Create", mock.Anything, mock.MatchedBy(func(created *domain.Task) bool {
				return created.Title == task.Title && created.UserID == userID
			})).
			Return(task, nil).
			Once()

		taskUseCase := usecase.NewTaskUseCase(repository, testContextTimeout)

		created, err := taskUseCase.Create(context.Background(), &domain.Task{Title: task.Title}, &userID)

		require.NoError(t, err)
		assert.Equal(t, task, created)
	})

	t.Run("repository error", func(t *testing.T) {
		repository := mocks.NewTaskRepository(t)
		repository.
			On("Create", mock.Anything, mock.AnythingOfType("*domain.Task")).
			Return(nil, errors.New("unexpected")).
			Once()

		taskUseCase := usecase.NewTaskUseCase(repository, testContextTimeout)

		created, err := taskUseCase.Create(context.Background(), &domain.Task{Title: "Test Title"}, &userID)

		assert.Nil(t, created)
		require.Error(t, err)

		var domainErr *domain.Error
		require.ErrorAs(t, err, &domainErr)
		assert.Equal(t, http.StatusInternalServerError, domainErr.StatusCode)
	})
}
