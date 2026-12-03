package controller

import (
	"github.com/NARUBROWN/spine/pkg/httperr"
	"github.com/NARUBROWN/spine/pkg/spine"
	"github.com/janghanul090801/spine-clean-architecture/domain"
)

// userIDFromContext reads the authenticated user ID stored by AuthInterceptor.
func userIDFromContext(ctx spine.Ctx) (*domain.ID, error) {
	value, ok := ctx.ExecutionContext().Get("id")
	if !ok {
		return nil, httperr.Unauthorized("unauthorized")
	}

	userID, ok := value.(*domain.ID)
	if !ok || userID == nil {
		return nil, httperr.Unauthorized("unauthorized")
	}

	return userID, nil
}
