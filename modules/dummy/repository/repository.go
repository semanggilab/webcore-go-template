package repository

import (
	"github.com/semanggilab/webcorego-template-mod/config"
	"github.com/webcore-go/webcore/app/core"
	"github.com/webcore-go/webcore/app/loader"
)

type IDummyRepository interface {
	GetInfo() error
}

type DummyRepository struct {
	Connnection loader.IDatabase
	Context     *core.AppContext
	Config      *config.ModuleConfig
}

func NewRepository(wctx *core.AppContext, config *config.ModuleConfig, conn loader.IDatabase) *DummyRepository {
	return &DummyRepository{
		Config:      config,
		Connnection: conn,
		Context:     wctx,
	}
}
