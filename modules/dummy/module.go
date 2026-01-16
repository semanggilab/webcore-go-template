package dummy

import (
	"github.com/semanggilab/webcorego-template-mod/config"
	"github.com/semanggilab/webcorego-template-mod/handler"
	"github.com/semanggilab/webcorego-template-mod/repository"
	"github.com/semanggilab/webcorego-template-mod/service"
	appConfig "github.com/webcore-go/webcore/app/config"
	"github.com/webcore-go/webcore/app/core"
	"github.com/webcore-go/webcore/app/loader"
	"github.com/webcore-go/webcore/app/logger"
)

const (
	ModuleName    = "dummy"
	ModuleVersion = "1.0.0"
)

// Module implements the module.Module interface
type Module struct {
	config     *config.ModuleConfig
	repository *repository.DummyRepository
	service    *service.DummyService
	handler    *handler.DummyHandler
	routes     []*core.ModuleRoute
}

// NewModule creates a new Module instance
func NewModule() *Module {
	return &Module{}
}

// Name returns the unique name of the module
func (m *Module) Name() string {
	return ModuleName
}

// Version returns the version of the module
func (m *Module) Version() string {
	return ModuleVersion
}

// Dependencies returns the dependencies of the module to other modules
func (m *Module) Dependencies() []string {
	return []string{}
}

// Init initializes the module with the given app and dependencies
func (m *Module) Init(ctx *core.AppContext) error {
	// Load configuration into ModuleConfig (bind to key)
	m.config = &config.ModuleConfig{}
	if err := core.LoadDefaultConfigModule(m.Name(), m.config); err != nil {
		return err
	}

	// Initialize module components
	// if lib, ok := libmanager.GetSingletonInstance(lName); ok {
	if lib, ok := core.Instance().Context.GetDefaultSingletonInstance("database"); ok {
		db := lib.(loader.IDatabase)
		m.repository = repository.NewRepository(ctx, m.config, db)
		m.service = service.NewService(ctx, m.repository)
		m.handler = handler.NewHandler(ctx, m.service)
	}

	// Register routes
	// m.registerRoutes(ctx.Root)

	// Register services and repositories
	// These can be accessed through the central registry
	logger.Info("ModuleA initialized successfully")

	return nil
}

func (m *Module) Destroy() error {
	return nil
}

func (m *Module) Config() appConfig.Configurable {
	return m.config
}

func (m *Module) Routes() []*core.ModuleRoute {
	return m.routes
}

// Services returns the services provided by this module
func (m *Module) Services() map[string]any {
	// Return services that can be used by other modules
	return map[string]any{
		"service": m.service,
	}
}

// Repositories returns the repositories provided by this module
func (m *Module) Repositories() map[string]any {
	// Return repositories that can be used by other modules
	return map[string]any{
		"repository": m.repository,
	}
}
