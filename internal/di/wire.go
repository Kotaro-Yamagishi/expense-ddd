//go:build wireinject
// +build wireinject

package di

import (
	"database/sql"
	"log/slog"

	"github.com/google/wire"
)

func InitializeApp(db *sql.DB, logger *slog.Logger) (*App, error) {
	wire.Build(
		repositorySet,
		domainServiceSet,
		commandUsecaseSet,
		queryUsecaseSet,
		handlerSet,
		wire.Struct(new(App), "*"),
	)
	return nil, nil
}
