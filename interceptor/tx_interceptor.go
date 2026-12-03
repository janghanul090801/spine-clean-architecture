package interceptor

import (
	"errors"
	"net/http"

	"github.com/NARUBROWN/spine/core"
	spinectx "github.com/NARUBROWN/spine/pkg/spine"
	"github.com/uptrace/bun"
)

type TxInterceptor struct {
	db *bun.DB
}

func NewTxInterceptor(db *bun.DB) *TxInterceptor {
	return &TxInterceptor{db: db}
}

func (*TxInterceptor) Constructor(db *bun.DB) *TxInterceptor {
	return NewTxInterceptor(db)
}

func (i *TxInterceptor) PreHandle(ctx spinectx.Ctx, _ core.HandlerMeta) error {
	request, ok := ctx.HTTPRequestContext()
	if !ok {
		return errors.New("HTTP request context unavailable")
	}

	switch request.Method() {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return nil
	}

	tx, err := i.db.BeginTx(ctx.ExecutionContext().Context(), nil)
	if err != nil {
		return err
	}

	ctx.ExecutionContext().Set("tx", tx)
	return nil
}

func (*TxInterceptor) PostHandle(spinectx.Ctx, core.HandlerMeta) {}

func (i *TxInterceptor) BeforeResponse(ctx spinectx.Ctx, _ core.HandlerMeta, executionErr error) error {
	value, ok := ctx.ExecutionContext().Get("tx")
	if !ok {
		return nil
	}

	tx, ok := value.(bun.Tx)
	if !ok {
		return errors.New("transaction has unexpected type")
	}

	if executionErr != nil {
		return tx.Rollback()
	}

	return tx.Commit()
}

func (*TxInterceptor) AfterCompletion(spinectx.Ctx, core.HandlerMeta, error) {}
