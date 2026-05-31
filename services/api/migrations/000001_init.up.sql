CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE projects (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  name varchar(128) NOT NULL,
  description text NOT NULL DEFAULT '',
  status varchar(32) NOT NULL DEFAULT 'draft',
  selected_panel_config_id uuid NULL,
  selected_bracket_config_id uuid NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz NULL
);

CREATE TABLE project_settings (
  project_id uuid PRIMARY KEY REFERENCES projects(id) ON DELETE CASCADE,
  obstacle_clearance numeric(12,4) NOT NULL DEFAULT 0.5,
  boundary_clearance numeric(12,4) NOT NULL DEFAULT 0.2,
  overhead_clearance numeric(12,4) NOT NULL DEFAULT 0.2,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE panel_configs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  panel_model varchar(128) NOT NULL UNIQUE,
  length numeric(12,4) NOT NULL CHECK (length > 0),
  width numeric(12,4) NOT NULL CHECK (width > 0),
  power numeric(12,4) NULL,
  manufacturer varchar(128) NULL,
  weight numeric(12,4) NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz NULL
);

CREATE TABLE bracket_configs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  bracket_model varchar(128) NOT NULL UNIQUE,
  height numeric(12,4) NOT NULL CHECK (height > 0 AND height <= 5),
  unit_price numeric(12,4) NULL,
  max_matrix_rows integer NULL,
  max_matrix_columns integer NULL,
  bracket_type varchar(64) NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz NULL
);

CREATE TABLE bracket_supported_panels (
  bracket_config_id uuid NOT NULL REFERENCES bracket_configs(id) ON DELETE CASCADE,
  panel_config_id uuid NOT NULL REFERENCES panel_configs(id) ON DELETE CASCADE,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (bracket_config_id, panel_config_id)
);

CREATE TABLE import_batches (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  status varchar(32) NOT NULL,
  total_rows integer NOT NULL DEFAULT 0,
  valid_rows integer NOT NULL DEFAULT 0,
  invalid_rows integer NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE site_objects (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  object_name varchar(128) NOT NULL,
  object_type varchar(64) NOT NULL,
  geometry_type varchar(32) NOT NULL DEFAULT 'Polygon',
  coordinates jsonb NOT NULL,
  height numeric(12,4) NOT NULL DEFAULT 0,
  base_height numeric(12,4) NOT NULL DEFAULT 0,
  allow_panel_overhead boolean NOT NULL DEFAULT false,
  remark text NULL,
  import_batch_id uuid NULL REFERENCES import_batches(id) ON DELETE SET NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_site_objects_project_id ON site_objects(project_id);
CREATE INDEX idx_site_objects_project_type ON site_objects(project_id, object_type);

CREATE TABLE import_validation_results (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  import_batch_id uuid NOT NULL REFERENCES import_batches(id) ON DELETE CASCADE,
  row_number integer NULL,
  level varchar(16) NOT NULL,
  code varchar(64) NOT NULL,
  message text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE design_runs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  status varchar(32) NOT NULL,
  selected_candidate_id uuid NULL,
  summary jsonb NOT NULL DEFAULT '{}'::jsonb,
  error_message text NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE design_candidates (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  design_run_id uuid NOT NULL REFERENCES design_runs(id) ON DELETE CASCADE,
  panel_config_id uuid NOT NULL REFERENCES panel_configs(id),
  bracket_config_id uuid NOT NULL REFERENCES bracket_configs(id),
  panel_count integer NOT NULL DEFAULT 0,
  bracket_count integer NOT NULL DEFAULT 0,
  matrix_count integer NOT NULL DEFAULT 0,
  total_area numeric(12,4) NOT NULL DEFAULT 0,
  score numeric(18,4) NOT NULL DEFAULT 0,
  is_selected boolean NOT NULL DEFAULT false,
  summary jsonb NOT NULL DEFAULT '{}'::jsonb,
  created_at timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE design_runs
  ADD CONSTRAINT fk_design_runs_selected_candidate
  FOREIGN KEY (selected_candidate_id) REFERENCES design_candidates(id);

CREATE TABLE matrix_groups (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  design_run_id uuid NULL REFERENCES design_runs(id) ON DELETE SET NULL,
  design_candidate_id uuid NULL REFERENCES design_candidates(id) ON DELETE SET NULL,
  rows integer NOT NULL,
  columns integer NOT NULL,
  orientation integer NOT NULL CHECK (orientation IN (0, 90)),
  height numeric(12,4) NOT NULL,
  bounding_geometry jsonb NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE panel_instances (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  design_run_id uuid NULL REFERENCES design_runs(id) ON DELETE SET NULL,
  design_candidate_id uuid NULL REFERENCES design_candidates(id) ON DELETE SET NULL,
  panel_config_id uuid NOT NULL REFERENCES panel_configs(id),
  matrix_group_id uuid NULL REFERENCES matrix_groups(id) ON DELETE SET NULL,
  x numeric(12,4) NOT NULL,
  y numeric(12,4) NOT NULL,
  width numeric(12,4) NOT NULL,
  length numeric(12,4) NOT NULL,
  height numeric(12,4) NOT NULL,
  orientation integer NOT NULL CHECK (orientation IN (0, 90)),
  geometry jsonb NOT NULL,
  source varchar(32) NOT NULL DEFAULT 'manual',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_panel_instances_project_id ON panel_instances(project_id);

CREATE TABLE bracket_points (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  design_run_id uuid NULL REFERENCES design_runs(id) ON DELETE SET NULL,
  design_candidate_id uuid NULL REFERENCES design_candidates(id) ON DELETE SET NULL,
  bracket_config_id uuid NOT NULL REFERENCES bracket_configs(id),
  matrix_group_id uuid NULL REFERENCES matrix_groups(id) ON DELETE SET NULL,
  x numeric(12,4) NOT NULL,
  y numeric(12,4) NOT NULL,
  height numeric(12,4) NOT NULL,
  source varchar(32) NOT NULL DEFAULT 'manual',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_bracket_points_project_id ON bracket_points(project_id);

CREATE TABLE dxf_exports (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  file_path text NOT NULL,
  panel_count integer NOT NULL DEFAULT 0,
  bracket_count integer NOT NULL DEFAULT 0,
  total_area numeric(12,4) NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_dxf_exports_project_id ON dxf_exports(project_id);
