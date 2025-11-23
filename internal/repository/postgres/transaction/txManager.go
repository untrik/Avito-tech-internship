package transaction

import (
	"context"
	"database/sql"
	"fmt"
)

type TxManager struct {
	db *sql.DB
}
type txKey struct{}

func NewTxManager(db *sql.DB) *TxManager {
	return &TxManager{db: db}
}
func contextWithTx(ctx context.Context, tx *sql.Tx) context.Context {
	return context.WithValue(ctx, txKey{}, tx)
}
func TxFromCtx(ctx context.Context) (*sql.Tx, bool) {
	tx, ok := ctx.Value(txKey{}).(*sql.Tx)
	return tx, ok
}
func (txM *TxManager) WithTx(ctx context.Context, fn func(ctx context.Context) error) error {
	const op = "repository.postgres.transaction.txManager.WithTX"
	tx, err := txM.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	ctxTx := contextWithTx(ctx, tx)
	if err := fn(ctxTx); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return fmt.Errorf("rollback error %s: %w", op, rbErr)
		}
		return fmt.Errorf("%s: %w", op, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}
