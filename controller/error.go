package controller

import (
	"errors"
	"net/http"

	"github.com/NARUBROWN/spine/pkg/httperr"
	"github.com/janghanul090801/spine-clean-architecture/domain"
)

func respondError(err error) error {
	status := http.StatusInternalServerError

	if pointer, ok := errors.AsType[*domain.Error](err); ok {
		status = pointer.StatusCode
	}

	if httpError, ok := errors.AsType[*httperr.HTTPError](err); ok {
		return httpError
	}

	return &httperr.HTTPError{
		Status:  status,
		Message: err.Error(),
		Cause:   err,
	}
}
