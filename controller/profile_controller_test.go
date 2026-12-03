package controller_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NARUBROWN/spine"
	echoplatform "github.com/NARUBROWN/spine-echo-platform"
	"github.com/NARUBROWN/spine/pkg/boot"
	"github.com/NARUBROWN/spine/pkg/constructor"
	"github.com/janghanul090801/spine-clean-architecture/config"
	"github.com/janghanul090801/spine-clean-architecture/controller"
	"github.com/janghanul090801/spine-clean-architecture/domain"
	"github.com/janghanul090801/spine-clean-architecture/domain/mocks"
	"github.com/janghanul090801/spine-clean-architecture/interceptor"
	"github.com/janghanul090801/spine-clean-architecture/internal/token"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

const testAccessTokenSecret = "profile-controller-test-secret"

func newProfileTestServer(t *testing.T, profileUseCase domain.ProfileUseCase) *httptest.Server {
	t.Helper()

	app := spine.New(echoplatform.Option())
	app.Constructor(
		constructor.Controller(&controller.ProfileController{}),
		constructor.Interceptor(&interceptor.AuthInterceptor{}),
		func() domain.ProfileUseCase { return profileUseCase },
		func() *zap.Logger { return zap.NewNop() },
	)

	prepared, err := app.Prepare(context.Background(), boot.Options{
		HTTP: &boot.HTTPOptions{},
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, prepared.Close(context.Background()))
	})

	handler, err := spine.NetHTTPHandler(prepared)
	require.NoError(t, err)

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server
}

func TestProfileControllerFetch(t *testing.T) {
	config.E.AccessTokenSecret = testAccessTokenSecret

	userID := domain.NewID()
	user := &domain.User{
		ID:    userID,
		Name:  "Test Name",
		Email: "test@gmail.com",
	}

	accessToken, err := token.CreateAccessToken(user, testAccessTokenSecret, 1)
	require.NoError(t, err)

	t.Run("success", func(t *testing.T) {
		want := &domain.Profile{
			Name:  user.Name,
			Email: user.Email,
		}

		profileUseCase := mocks.NewProfileUseCase(t)
		profileUseCase.
			On("GetProfileByID", mock.Anything, &userID).
			Return(want, nil).
			Once()

		server := newProfileTestServer(t, profileUseCase)

		req, err := http.NewRequest(http.MethodGet, server.URL+"/profile", nil)
		require.NoError(t, err)
		req.Header.Set("Authorization", "Bearer "+accessToken)

		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var got domain.Profile
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&got))
		assert.Equal(t, *want, got)
	})

	t.Run("usecase error", func(t *testing.T) {
		profileUseCase := mocks.NewProfileUseCase(t)
		profileUseCase.
			On("GetProfileByID", mock.Anything, &userID).
			Return(nil, domain.NewInternalServerError(errors.New("unexpected"))).
			Once()

		server := newProfileTestServer(t, profileUseCase)

		req, err := http.NewRequest(http.MethodGet, server.URL+"/profile", nil)
		require.NoError(t, err)
		req.Header.Set("Authorization", "Bearer "+accessToken)

		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	})
}
