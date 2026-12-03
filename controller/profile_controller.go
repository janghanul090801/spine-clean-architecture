package controller

import (
	"github.com/NARUBROWN/spine/pkg/api"
	"github.com/NARUBROWN/spine/pkg/httpx"
	"github.com/NARUBROWN/spine/pkg/spine"
	"github.com/janghanul090801/spine-clean-architecture/domain"
	"github.com/janghanul090801/spine-clean-architecture/interceptor"
)

type ProfileController struct {
	profileService domain.ProfileUseCase
}

func (*ProfileController) Constructor(profileService domain.ProfileUseCase) *ProfileController {
	return &ProfileController{
		profileService: profileService,
	}
}

func (pc *ProfileController) RegisterRoutes(r *api.Registry) {
	auth := (*interceptor.AuthInterceptor)(nil)
	r.GET("/profile", pc.Fetch, api.Interceptors(auth))
}

func (pc *ProfileController) Fetch(ctx spine.Ctx) (httpx.Response[domain.Profile], error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return httpx.Response[domain.Profile]{}, err
	}

	profile, err := pc.profileService.GetProfileByID(ctx.ExecutionContext().Context(), userID)
	if err != nil {
		return httpx.Response[domain.Profile]{}, respondError(err)
	}

	return httpx.Response[domain.Profile]{
		Body: *profile,
	}, nil
}
