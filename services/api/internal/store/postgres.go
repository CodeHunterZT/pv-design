package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresStore struct {
	db *pgxpool.Pool
}

func NewPostgresStore(db *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{db: db}
}

func (s *PostgresStore) ListProjects(ctx context.Context) ([]Project, error) {
	rows, err := s.db.Query(ctx, `
		SELECT p.id::text, p.name, p.description, p.status,
		       p.selected_panel_config_id::text, p.selected_bracket_config_id::text,
		       ps.obstacle_clearance, ps.boundary_clearance, ps.overhead_clearance
		FROM projects p
		JOIN project_settings ps ON ps.project_id = p.id
		WHERE p.deleted_at IS NULL
		ORDER BY p.created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	projects := make([]Project, 0)
	for rows.Next() {
		project, err := scanProject(rows)
		if err != nil {
			return nil, err
		}
		projects = append(projects, project)
	}
	return projects, rows.Err()
}

func (s *PostgresStore) CreateProject(ctx context.Context, params CreateProjectParams) (Project, error) {
	settings := withDefaultSettings(params.Settings)
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return Project{}, err
	}
	defer rollback(ctx, tx)

	var project Project
	err = tx.QueryRow(ctx, `
		INSERT INTO projects (name, description)
		VALUES ($1, $2)
		RETURNING id::text, name, description, status, selected_panel_config_id::text, selected_bracket_config_id::text`,
		params.Name, params.Description,
	).Scan(&project.ID, &project.Name, &project.Description, &project.Status, &project.SelectedPanelConfigID, &project.SelectedBracketConfigID)
	if err != nil {
		return Project{}, err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO project_settings (project_id, obstacle_clearance, boundary_clearance, overhead_clearance)
		VALUES ($1, $2, $3, $4)`,
		project.ID, settings.ObstacleClearance, settings.BoundaryClearance, settings.OverheadClearance,
	)
	if err != nil {
		return Project{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Project{}, err
	}
	project.Settings = settings
	return project, nil
}

func (s *PostgresStore) GetProject(ctx context.Context, id string) (Project, error) {
	row := s.db.QueryRow(ctx, `
		SELECT p.id::text, p.name, p.description, p.status,
		       p.selected_panel_config_id::text, p.selected_bracket_config_id::text,
		       ps.obstacle_clearance, ps.boundary_clearance, ps.overhead_clearance
		FROM projects p
		JOIN project_settings ps ON ps.project_id = p.id
		WHERE p.id = $1 AND p.deleted_at IS NULL`, id)
	project, err := scanProject(row)
	return project, mapNotFound(err)
}

func (s *PostgresStore) UpdateProject(ctx context.Context, id string, params UpdateProjectParams) (Project, error) {
	_, err := s.db.Exec(ctx, `
		UPDATE projects
		SET name = $2, description = $3, status = $4, updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL`, id, params.Name, params.Description, params.Status)
	if err != nil {
		return Project{}, err
	}
	project, err := s.GetProject(ctx, id)
	return project, mapNotFound(err)
}

func (s *PostgresStore) DeleteProject(ctx context.Context, id string) error {
	_, err := s.db.Exec(ctx, `UPDATE projects SET deleted_at = now(), updated_at = now() WHERE id = $1`, id)
	return err
}

func (s *PostgresStore) CopyProject(ctx context.Context, id string) (Project, error) {
	project, err := s.GetProject(ctx, id)
	if err != nil {
		return Project{}, err
	}
	return s.CreateProject(ctx, CreateProjectParams{
		Name:        project.Name + " Copy",
		Description: project.Description,
		Settings:    project.Settings,
	})
}

func (s *PostgresStore) GetProjectSettings(ctx context.Context, projectID string) (ProjectSettings, error) {
	var settings ProjectSettings
	err := s.db.QueryRow(ctx, `
		SELECT obstacle_clearance, boundary_clearance, overhead_clearance
		FROM project_settings
		WHERE project_id = $1`, projectID,
	).Scan(&settings.ObstacleClearance, &settings.BoundaryClearance, &settings.OverheadClearance)
	return settings, mapNotFound(err)
}

func (s *PostgresStore) UpdateProjectSettings(ctx context.Context, projectID string, settings ProjectSettings) (ProjectSettings, error) {
	settings = withDefaultSettings(settings)
	_, err := s.db.Exec(ctx, `
		UPDATE project_settings
		SET obstacle_clearance = $2, boundary_clearance = $3, overhead_clearance = $4, updated_at = now()
		WHERE project_id = $1`,
		projectID, settings.ObstacleClearance, settings.BoundaryClearance, settings.OverheadClearance,
	)
	return settings, err
}

func (s *PostgresStore) ListPanelConfigs(ctx context.Context) ([]PanelConfig, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id::text, panel_model, length, width, power, manufacturer, weight
		FROM panel_configs
		WHERE deleted_at IS NULL
		ORDER BY panel_model ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]PanelConfig, 0)
	for rows.Next() {
		item, err := scanPanelConfig(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *PostgresStore) CreatePanelConfig(ctx context.Context, params CreatePanelConfigParams) (PanelConfig, error) {
	var item PanelConfig
	err := s.db.QueryRow(ctx, `
		INSERT INTO panel_configs (panel_model, length, width, power, manufacturer, weight)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id::text, panel_model, length, width, power, manufacturer, weight`,
		params.PanelModel, params.Length, params.Width, params.Power, params.Manufacturer, params.Weight,
	).Scan(&item.ID, &item.PanelModel, &item.Length, &item.Width, &item.Power, &item.Manufacturer, &item.Weight)
	item.Area = item.Length * item.Width
	return item, mapNotFound(err)
}

func (s *PostgresStore) UpdatePanelConfig(ctx context.Context, id string, params CreatePanelConfigParams) (PanelConfig, error) {
	var item PanelConfig
	err := s.db.QueryRow(ctx, `
		UPDATE panel_configs
		SET panel_model = $2, length = $3, width = $4, power = $5, manufacturer = $6, weight = $7, updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING id::text, panel_model, length, width, power, manufacturer, weight`,
		id, params.PanelModel, params.Length, params.Width, params.Power, params.Manufacturer, params.Weight,
	).Scan(&item.ID, &item.PanelModel, &item.Length, &item.Width, &item.Power, &item.Manufacturer, &item.Weight)
	item.Area = item.Length * item.Width
	return item, mapNotFound(err)
}

func (s *PostgresStore) DeletePanelConfig(ctx context.Context, id string) error {
	_, err := s.db.Exec(ctx, `UPDATE panel_configs SET deleted_at = now(), updated_at = now() WHERE id = $1`, id)
	return err
}

func (s *PostgresStore) ListBracketConfigs(ctx context.Context) ([]BracketConfig, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id::text, bracket_model, height, unit_price, max_matrix_rows, max_matrix_columns, bracket_type
		FROM bracket_configs
		WHERE deleted_at IS NULL
		ORDER BY bracket_model ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]BracketConfig, 0)
	for rows.Next() {
		item, err := scanBracketConfig(rows)
		if err != nil {
			return nil, err
		}
		item.SupportedPanelConfigIDs, err = s.listSupportedPanelIDs(ctx, item.ID)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *PostgresStore) CreateBracketConfig(ctx context.Context, params CreateBracketConfigParams) (BracketConfig, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return BracketConfig{}, err
	}
	defer rollback(ctx, tx)

	item, err := insertBracketConfig(ctx, tx, params)
	if err != nil {
		return BracketConfig{}, err
	}
	if err := replaceSupportedPanels(ctx, tx, item.ID, params.SupportedPanelConfigIDs); err != nil {
		return BracketConfig{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return BracketConfig{}, err
	}
	item.SupportedPanelConfigIDs = params.SupportedPanelConfigIDs
	return item, nil
}

func (s *PostgresStore) UpdateBracketConfig(ctx context.Context, id string, params CreateBracketConfigParams) (BracketConfig, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return BracketConfig{}, err
	}
	defer rollback(ctx, tx)

	var item BracketConfig
	err = tx.QueryRow(ctx, `
		UPDATE bracket_configs
		SET bracket_model = $2, height = $3, unit_price = $4, max_matrix_rows = $5,
		    max_matrix_columns = $6, bracket_type = $7, updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING id::text, bracket_model, height, unit_price, max_matrix_rows, max_matrix_columns, bracket_type`,
		id, params.BracketModel, params.Height, params.UnitPrice, params.MaxMatrixRows, params.MaxMatrixColumns, params.BracketType,
	).Scan(&item.ID, &item.BracketModel, &item.Height, &item.UnitPrice, &item.MaxMatrixRows, &item.MaxMatrixColumns, &item.BracketType)
	if err != nil {
		return BracketConfig{}, err
	}
	if err := replaceSupportedPanels(ctx, tx, item.ID, params.SupportedPanelConfigIDs); err != nil {
		return BracketConfig{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return BracketConfig{}, err
	}
	item.SupportedPanelConfigIDs = params.SupportedPanelConfigIDs
	return item, nil
}

func (s *PostgresStore) DeleteBracketConfig(ctx context.Context, id string) error {
	_, err := s.db.Exec(ctx, `UPDATE bracket_configs SET deleted_at = now(), updated_at = now() WHERE id = $1`, id)
	return err
}

func (s *PostgresStore) listSupportedPanelIDs(ctx context.Context, bracketID string) ([]string, error) {
	rows, err := s.db.Query(ctx, `
		SELECT panel_config_id::text
		FROM bracket_supported_panels
		WHERE bracket_config_id = $1
		ORDER BY created_at ASC`, bracketID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func insertBracketConfig(ctx context.Context, tx pgx.Tx, params CreateBracketConfigParams) (BracketConfig, error) {
	var item BracketConfig
	err := tx.QueryRow(ctx, `
		INSERT INTO bracket_configs (bracket_model, height, unit_price, max_matrix_rows, max_matrix_columns, bracket_type)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id::text, bracket_model, height, unit_price, max_matrix_rows, max_matrix_columns, bracket_type`,
		params.BracketModel, params.Height, params.UnitPrice, params.MaxMatrixRows, params.MaxMatrixColumns, params.BracketType,
	).Scan(&item.ID, &item.BracketModel, &item.Height, &item.UnitPrice, &item.MaxMatrixRows, &item.MaxMatrixColumns, &item.BracketType)
	return item, err
}

func replaceSupportedPanels(ctx context.Context, tx pgx.Tx, bracketID string, panelIDs []string) error {
	if _, err := tx.Exec(ctx, `DELETE FROM bracket_supported_panels WHERE bracket_config_id = $1`, bracketID); err != nil {
		return err
	}
	for _, panelID := range panelIDs {
		if _, err := uuid.Parse(panelID); err != nil {
			return fmt.Errorf("invalid panel id %q: %w", panelID, err)
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO bracket_supported_panels (bracket_config_id, panel_config_id)
			VALUES ($1, $2)`, bracketID, panelID)
		if err != nil {
			return err
		}
	}
	return nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanProject(row scanner) (Project, error) {
	var project Project
	err := row.Scan(
		&project.ID,
		&project.Name,
		&project.Description,
		&project.Status,
		&project.SelectedPanelConfigID,
		&project.SelectedBracketConfigID,
		&project.Settings.ObstacleClearance,
		&project.Settings.BoundaryClearance,
		&project.Settings.OverheadClearance,
	)
	return project, err
}

func scanPanelConfig(row scanner) (PanelConfig, error) {
	var item PanelConfig
	err := row.Scan(&item.ID, &item.PanelModel, &item.Length, &item.Width, &item.Power, &item.Manufacturer, &item.Weight)
	item.Area = item.Length * item.Width
	return item, err
}

func scanBracketConfig(row scanner) (BracketConfig, error) {
	var item BracketConfig
	err := row.Scan(&item.ID, &item.BracketModel, &item.Height, &item.UnitPrice, &item.MaxMatrixRows, &item.MaxMatrixColumns, &item.BracketType)
	return item, err
}

func withDefaultSettings(settings ProjectSettings) ProjectSettings {
	if settings.ObstacleClearance == 0 {
		settings.ObstacleClearance = 0.5
	}
	if settings.BoundaryClearance == 0 {
		settings.BoundaryClearance = 0.2
	}
	if settings.OverheadClearance == 0 {
		settings.OverheadClearance = 0.2
	}
	return settings
}

func rollback(ctx context.Context, tx pgx.Tx) {
	_ = tx.Rollback(ctx)
}

func mapNotFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}
