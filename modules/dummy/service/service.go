package service

import (
	"context"

	"github.com/semanggilab/webcorego-template-mod/repository"
	"github.com/webcore-go/webcore/app/core"
)

// UserService defines the interface for user operations
type IDummyService interface {
	GetInfo(ctx context.Context) error
}

// Service represents the service layer for module-a
type DummyService struct {
	// Repository
	dummyRepository *repository.DummyRepository
}

// NewService creates a new Service instance
func NewService(wctx *core.AppContext, dummyRepository *repository.DummyRepository) *DummyService {
	return &DummyService{
		dummyRepository: dummyRepository,
	}
}
