package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"pv-design/services/api/internal/config"
	"pv-design/services/api/internal/store"
)

func TestCreateProject(t *testing.T) {
	router := NewRouter(config.Config{AppEnv: "test"}, newMemoryStore())
	body := bytes.NewBufferString(`{"name":"站点A","description":"测试工程"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/projects", body)
	res := httptest.NewRecorder()

	router.ServeHTTP(res, req)

	if res.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s", res.Code, res.Body.String())
	}
	var project store.Project
	if err := json.NewDecoder(res.Body).Decode(&project); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if project.Name != "站点A" {
		t.Fatalf("expected project name, got %q", project.Name)
	}
	if project.Settings.ObstacleClearance != 0.5 {
		t.Fatalf("expected default obstacle clearance, got %v", project.Settings.ObstacleClearance)
	}
}

func TestCreatePanelRejectsInvalidSize(t *testing.T) {
	router := NewRouter(config.Config{AppEnv: "test"}, newMemoryStore())
	body := bytes.NewBufferString(`{"panelModel":"PV-A","length":0,"width":1.2}`)
	req := httptest.NewRequest(http.MethodPost, "/api/panel-configs", body)
	res := httptest.NewRecorder()

	router.ServeHTTP(res, req)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", res.Code)
	}
}

func TestCreatePanelCalculatesArea(t *testing.T) {
	router := NewRouter(config.Config{AppEnv: "test"}, newMemoryStore())
	body := bytes.NewBufferString(`{"panelModel":"PV-A","length":2,"width":1.2}`)
	req := httptest.NewRequest(http.MethodPost, "/api/panel-configs", body)
	res := httptest.NewRecorder()

	router.ServeHTTP(res, req)

	if res.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s", res.Code, res.Body.String())
	}
	var panel store.PanelConfig
	if err := json.NewDecoder(res.Body).Decode(&panel); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if panel.Area != 2.4 {
		t.Fatalf("expected area 2.4, got %v", panel.Area)
	}
}

func TestCreateBracketRejectsHeightAboveFiveMeters(t *testing.T) {
	router := NewRouter(config.Config{AppEnv: "test"}, newMemoryStore())
	body := bytes.NewBufferString(`{"bracketModel":"B-A","height":5.1}`)
	req := httptest.NewRequest(http.MethodPost, "/api/bracket-configs", body)
	res := httptest.NewRecorder()

	router.ServeHTTP(res, req)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", res.Code)
	}
}

type memoryStore struct {
	projects map[string]store.Project
	panels   map[string]store.PanelConfig
	brackets map[string]store.BracketConfig
	nextID   int
}

func newMemoryStore() *memoryStore {
	return &memoryStore{
		projects: make(map[string]store.Project),
		panels:   make(map[string]store.PanelConfig),
		brackets: make(map[string]store.BracketConfig),
	}
}

func (s *memoryStore) id() string {
	s.nextID++
	return string(rune('a' + s.nextID))
}

func (s *memoryStore) ListProjects(context.Context) ([]store.Project, error) {
	items := make([]store.Project, 0, len(s.projects))
	for _, item := range s.projects {
		items = append(items, item)
	}
	return items, nil
}

func (s *memoryStore) CreateProject(_ context.Context, params store.CreateProjectParams) (store.Project, error) {
	settings := params.Settings
	if settings.ObstacleClearance == 0 {
		settings.ObstacleClearance = 0.5
	}
	if settings.BoundaryClearance == 0 {
		settings.BoundaryClearance = 0.2
	}
	if settings.OverheadClearance == 0 {
		settings.OverheadClearance = 0.2
	}
	project := store.Project{
		ID:          s.id(),
		Name:        params.Name,
		Description: params.Description,
		Status:      "draft",
		Settings:    settings,
	}
	s.projects[project.ID] = project
	return project, nil
}

func (s *memoryStore) GetProject(_ context.Context, id string) (store.Project, error) {
	item, ok := s.projects[id]
	if !ok {
		return store.Project{}, store.ErrNotFound
	}
	return item, nil
}

func (s *memoryStore) UpdateProject(_ context.Context, id string, params store.UpdateProjectParams) (store.Project, error) {
	item, err := s.GetProject(context.Background(), id)
	if err != nil {
		return store.Project{}, err
	}
	item.Name = params.Name
	item.Description = params.Description
	item.Status = params.Status
	s.projects[id] = item
	return item, nil
}

func (s *memoryStore) DeleteProject(_ context.Context, id string) error {
	delete(s.projects, id)
	return nil
}

func (s *memoryStore) CopyProject(ctx context.Context, id string) (store.Project, error) {
	item, err := s.GetProject(ctx, id)
	if err != nil {
		return store.Project{}, err
	}
	return s.CreateProject(ctx, store.CreateProjectParams{Name: item.Name + " Copy", Description: item.Description, Settings: item.Settings})
}

func (s *memoryStore) GetProjectSettings(ctx context.Context, projectID string) (store.ProjectSettings, error) {
	item, err := s.GetProject(ctx, projectID)
	return item.Settings, err
}

func (s *memoryStore) UpdateProjectSettings(ctx context.Context, projectID string, settings store.ProjectSettings) (store.ProjectSettings, error) {
	item, err := s.GetProject(ctx, projectID)
	if err != nil {
		return store.ProjectSettings{}, err
	}
	item.Settings = settings
	s.projects[projectID] = item
	return settings, nil
}

func (s *memoryStore) ListPanelConfigs(context.Context) ([]store.PanelConfig, error) {
	items := make([]store.PanelConfig, 0, len(s.panels))
	for _, item := range s.panels {
		items = append(items, item)
	}
	return items, nil
}

func (s *memoryStore) CreatePanelConfig(_ context.Context, params store.CreatePanelConfigParams) (store.PanelConfig, error) {
	item := store.PanelConfig{
		ID:           s.id(),
		PanelModel:   params.PanelModel,
		Length:       params.Length,
		Width:        params.Width,
		Area:         params.Length * params.Width,
		Power:        params.Power,
		Manufacturer: params.Manufacturer,
		Weight:       params.Weight,
	}
	s.panels[item.ID] = item
	return item, nil
}

func (s *memoryStore) UpdatePanelConfig(_ context.Context, id string, params store.CreatePanelConfigParams) (store.PanelConfig, error) {
	item, ok := s.panels[id]
	if !ok {
		return store.PanelConfig{}, store.ErrNotFound
	}
	item.PanelModel = params.PanelModel
	item.Length = params.Length
	item.Width = params.Width
	item.Area = params.Length * params.Width
	s.panels[id] = item
	return item, nil
}

func (s *memoryStore) DeletePanelConfig(_ context.Context, id string) error {
	delete(s.panels, id)
	return nil
}

func (s *memoryStore) ListBracketConfigs(context.Context) ([]store.BracketConfig, error) {
	items := make([]store.BracketConfig, 0, len(s.brackets))
	for _, item := range s.brackets {
		items = append(items, item)
	}
	return items, nil
}

func (s *memoryStore) CreateBracketConfig(_ context.Context, params store.CreateBracketConfigParams) (store.BracketConfig, error) {
	item := store.BracketConfig{
		ID:                      s.id(),
		BracketModel:            params.BracketModel,
		Height:                  params.Height,
		UnitPrice:               params.UnitPrice,
		MaxMatrixRows:           params.MaxMatrixRows,
		MaxMatrixColumns:        params.MaxMatrixColumns,
		BracketType:             params.BracketType,
		SupportedPanelConfigIDs: params.SupportedPanelConfigIDs,
	}
	s.brackets[item.ID] = item
	return item, nil
}

func (s *memoryStore) UpdateBracketConfig(_ context.Context, id string, params store.CreateBracketConfigParams) (store.BracketConfig, error) {
	item, ok := s.brackets[id]
	if !ok {
		return store.BracketConfig{}, store.ErrNotFound
	}
	item.BracketModel = params.BracketModel
	item.Height = params.Height
	item.SupportedPanelConfigIDs = params.SupportedPanelConfigIDs
	s.brackets[id] = item
	return item, nil
}

func (s *memoryStore) DeleteBracketConfig(_ context.Context, id string) error {
	delete(s.brackets, id)
	return nil
}
