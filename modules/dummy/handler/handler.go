package handler

import (
	"github.com/semanggilab/webcorego-template-mod/service"
	"github.com/webcore-go/webcore/app/core"
)

// Handler handles HTTP requests for module-a
type DummyHandler struct {
	// Service
	dummyService *service.DummyService
}

// NewHandler creates a new Handler instance
func NewHandler(wctx *core.AppContext, dummyService *service.DummyService) *DummyHandler {
	return &DummyHandler{
		dummyService: dummyService,
	}
}
