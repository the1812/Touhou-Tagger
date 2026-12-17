package bridge

import (
	"context"
	"fmt"
	"sync"

	"github.com/the1812/Touhou-Tagger/go/internal/application"
	"github.com/the1812/Touhou-Tagger/go/internal/config"
	"github.com/the1812/Touhou-Tagger/go/internal/domain"
	"github.com/the1812/Touhou-Tagger/go/internal/source"
	wails "github.com/wailsapp/wails/v3/pkg/application"
)

type BackendOptions struct {
	Context context.Context
	Config  config.StoredSettings
	Service *application.Service
}

type Backend struct {
	Workspace  *WorkspaceService
	Batch      *BatchService
	Settings   *SettingsService
	Appearance *AppearanceService
	Dump       *DumpService

	plans   *planStore
	catalog *candidateCatalog
	desktop *desktopService
	ops     *writeOperationManager
}

type runtimeState struct {
	mu          sync.RWMutex
	config      config.StoredSettings
	baseService *application.Service
	sources     []SourceOption
}

func NewBackend(options BackendOptions) *Backend {
	ctx := options.Context
	if ctx == nil {
		ctx = context.Background()
	}
	operations := newWriteOperationManager(ctx)
	runtime := &runtimeState{
		config:      options.Config,
		baseService: options.Service,
	}
	for _, provider := range options.Service.Sources() {
		_, searchable := provider.(source.SearchableSource)
		runtime.sources = append(runtime.sources, SourceOption{
			Value: provider.ID(), Label: provider.Name(), SupportsSearch: searchable,
		})
	}
	runtime.config.Source = searchableSourceOrDefault(runtime.config.Source, runtime.sources)
	plans := newPlanStore()
	catalog := newCandidateCatalog()
	desktop := newDesktopService()
	planner := &planCoordinator{
		runtime: runtime,
		store:   plans,
		catalog: catalog,
		ops:     operations,
	}
	workspace := &WorkspaceService{
		runtime: runtime,
		planner: planner,
		catalog: catalog,
		desktop: desktop,
		ops:     operations,
	}
	batch := &BatchService{
		runtime:   runtime,
		planner:   planner,
		catalog:   catalog,
		desktop:   desktop,
		ops:       operations,
		loadSlots: make(chan struct{}, 4),
		sessions:  make(map[string]*batchSession),
	}
	settings := &SettingsService{runtime: runtime}
	appearance := &AppearanceService{desktop: desktop}
	return &Backend{
		Workspace:  workspace,
		Batch:      batch,
		Settings:   settings,
		Appearance: appearance,
		Dump:       &DumpService{runtime: runtime, desktop: desktop, ops: operations},
		plans:      plans,
		catalog:    catalog,
		desktop:    desktop,
		ops:        operations,
	}
}

func (backend *Backend) Attach(app *wails.App, window *wails.WebviewWindow) {
	backend.ops.setEmitter(func(name string, value any) {
		app.Event.Emit(name, value)
	})
	backend.desktop.attach(app, window)
}

func (backend *Backend) Close() {
	backend.ops.close()
	backend.plans.clear()
	backend.catalog.clear()
}

func (runtime *runtimeState) albumService(album application.Album, sourceName string) (*application.Service, error) {
	value := album.Options.Metadata()
	if sourceName != "" && album.Scan.MetadataPath == "" {
		value.Source = sourceName
	}
	if value.Source != domain.LocalJSONSource && !runtime.searchableSource(value.Source) {
		return nil, fmt.Errorf("数据源 %q 不支持专辑搜索", value.Source)
	}
	return runtime.baseService.With(value, nil), nil
}

func (runtime *runtimeState) getConfig() config.StoredSettings {
	runtime.mu.RLock()
	defer runtime.mu.RUnlock()
	return runtime.config
}

func (runtime *runtimeState) setConfig(settings config.StoredSettings) {
	runtime.mu.Lock()
	runtime.config = settings
	runtime.mu.Unlock()
}

func (runtime *runtimeState) getSources() []SourceOption {
	return dtoSlice(runtime.sources)
}

func (runtime *runtimeState) searchableSource(value string) bool {
	for _, option := range runtime.sources {
		if option.Value == value {
			return option.SupportsSearch
		}
	}
	return false
}
