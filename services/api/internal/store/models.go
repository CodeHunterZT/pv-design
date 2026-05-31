package store

import (
	"context"
	"errors"
)

var ErrNotFound = errors.New("resource not found")

type Project struct {
	ID                      string          `json:"id"`
	Name                    string          `json:"name"`
	Description             string          `json:"description"`
	Status                  string          `json:"status"`
	SelectedPanelConfigID   *string         `json:"selectedPanelConfigId,omitempty"`
	SelectedBracketConfigID *string         `json:"selectedBracketConfigId,omitempty"`
	Settings                ProjectSettings `json:"settings"`
}

type ProjectSettings struct {
	ObstacleClearance float64 `json:"obstacleClearance"`
	BoundaryClearance float64 `json:"boundaryClearance"`
	OverheadClearance float64 `json:"overheadClearance"`
}

type PanelConfig struct {
	ID           string   `json:"id"`
	PanelModel   string   `json:"panelModel"`
	Length       float64  `json:"length"`
	Width        float64  `json:"width"`
	Area         float64  `json:"area"`
	Power        *float64 `json:"power,omitempty"`
	Manufacturer *string  `json:"manufacturer,omitempty"`
	Weight       *float64 `json:"weight,omitempty"`
}

type BracketConfig struct {
	ID                      string   `json:"id"`
	BracketModel            string   `json:"bracketModel"`
	Height                  float64  `json:"height"`
	UnitPrice               *float64 `json:"unitPrice,omitempty"`
	MaxMatrixRows           *int     `json:"maxMatrixRows,omitempty"`
	MaxMatrixColumns        *int     `json:"maxMatrixColumns,omitempty"`
	BracketType             *string  `json:"bracketType,omitempty"`
	SupportedPanelConfigIDs []string `json:"supportedPanelConfigIds"`
}

type CreateProjectParams struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Settings    ProjectSettings `json:"settings"`
}

type UpdateProjectParams struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

type CreatePanelConfigParams struct {
	PanelModel   string   `json:"panelModel"`
	Length       float64  `json:"length"`
	Width        float64  `json:"width"`
	Power        *float64 `json:"power"`
	Manufacturer *string  `json:"manufacturer"`
	Weight       *float64 `json:"weight"`
}

type CreateBracketConfigParams struct {
	BracketModel            string   `json:"bracketModel"`
	Height                  float64  `json:"height"`
	UnitPrice               *float64 `json:"unitPrice"`
	MaxMatrixRows           *int     `json:"maxMatrixRows"`
	MaxMatrixColumns        *int     `json:"maxMatrixColumns"`
	BracketType             *string  `json:"bracketType"`
	SupportedPanelConfigIDs []string `json:"supportedPanelConfigIds"`
}

type Store interface {
	ListProjects(ctx context.Context) ([]Project, error)
	CreateProject(ctx context.Context, params CreateProjectParams) (Project, error)
	GetProject(ctx context.Context, id string) (Project, error)
	UpdateProject(ctx context.Context, id string, params UpdateProjectParams) (Project, error)
	DeleteProject(ctx context.Context, id string) error
	CopyProject(ctx context.Context, id string) (Project, error)
	GetProjectSettings(ctx context.Context, projectID string) (ProjectSettings, error)
	UpdateProjectSettings(ctx context.Context, projectID string, settings ProjectSettings) (ProjectSettings, error)

	ListPanelConfigs(ctx context.Context) ([]PanelConfig, error)
	CreatePanelConfig(ctx context.Context, params CreatePanelConfigParams) (PanelConfig, error)
	UpdatePanelConfig(ctx context.Context, id string, params CreatePanelConfigParams) (PanelConfig, error)
	DeletePanelConfig(ctx context.Context, id string) error

	ListBracketConfigs(ctx context.Context) ([]BracketConfig, error)
	CreateBracketConfig(ctx context.Context, params CreateBracketConfigParams) (BracketConfig, error)
	UpdateBracketConfig(ctx context.Context, id string, params CreateBracketConfigParams) (BracketConfig, error)
	DeleteBracketConfig(ctx context.Context, id string) error
}
