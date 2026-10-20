// Package database
package database

import (
	"context"

	"gorm.io/gorm"
)

type txKey struct{}

// TxManager define o contrato para executar funções atômicas
type TxManager interface {
	DoInTx(ctx context.Context, fn func(ctxTx context.Context) error) error
}

type txManager struct {
	db *gorm.DB
}

// NewTxManager inicializa o gerenciador
func NewTxManager(db *gorm.DB) TxManager {
	return &txManager{db: db}
}

// DoInTx encapsula a execução dentro de uma transação do GORM.
// Se a função 'fn' retornar erro, o GORM faz Rollback automático. Se retornar nil, faz Commit.
func (tm *txManager) DoInTx(ctx context.Context, fn func(ctxTx context.Context) error) error {
	return tm.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Injeta a transação ativa dentro de um novo contexto clone
		ctxTx := context.WithValue(ctx, txKey{}, tx)

		// Executa a sua regra de negócio passando esse novo contexto
		return fn(ctxTx)
	})
}

// ExtractTx é usado pelos Repositórios.
// Ele verifica se há uma transação ativa no contexto. Se sim, usa ela. Se não, usa a conexão normal.
func ExtractTx(ctx context.Context, db *gorm.DB) *gorm.DB {
	if tx, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return tx
	}
	return db
}
