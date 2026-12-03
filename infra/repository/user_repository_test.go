package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/janghanul090801/spine-clean-architecture/domain"
	"github.com/janghanul090801/spine-clean-architecture/infra/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
)

func newMockDB(t *testing.T) (*bun.DB, sqlmock.Sqlmock) {
	t.Helper()

	sqldb, mock, err := sqlmock.New()
	require.NoError(t, err)

	db := bun.NewDB(sqldb, pgdialect.New())
	t.Cleanup(func() {
		_ = db.Close()
	})

	return db, mock
}

func TestUserRepositoryCreate(t *testing.T) {
	ctx := context.Background()
	db, mock := newMockDB(t)
	repo := repository.NewUserRepository(db)

	createdAt := time.Now()
	mock.ExpectQuery(`INSERT INTO "users" \("id", "name", "email", "password", "created_at"\) VALUES \('.*', 'hanul', 'hanul@gmail.com', '123456', DEFAULT\) RETURNING "created_at"`).
		WillReturnRows(sqlmock.NewRows([]string{"created_at"}).AddRow(createdAt))

	user, err := repo.Create(ctx, &domain.User{
		Name:     "hanul",
		Email:    "hanul@gmail.com",
		Password: "123456",
	})

	require.NoError(t, err)
	assert.Equal(t, "hanul", user.Name)
	assert.Equal(t, "hanul@gmail.com", user.Email)
	assert.Equal(t, createdAt, user.CreatedAt)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryFindByEmail(t *testing.T) {
	ctx := context.Background()
	db, mock := newMockDB(t)
	repo := repository.NewUserRepository(db)

	id := uuid.New()
	createdAt := time.Now()
	mock.ExpectQuery(`SELECT .* FROM "users" AS "user_model" WHERE .*hanul@gmail.com.* LIMIT 1`).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "name", "email", "password", "created_at",
		}).AddRow(id.String(), "hanul", "hanul@gmail.com", "123456", createdAt))

	user, err := repo.FindByEmail(ctx, "hanul@gmail.com")

	require.NoError(t, err)
	assert.Equal(t, id, uuid.UUID(user.ID))
	assert.Equal(t, "hanul", user.Name)
	assert.Equal(t, "hanul@gmail.com", user.Email)
	assert.Equal(t, createdAt, user.CreatedAt)
	require.NoError(t, mock.ExpectationsWereMet())
}
