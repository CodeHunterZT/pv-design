# PV光伏板自动设计系统架构设计

## 1. 架构目标

本系统面向运营商站点光伏板自动设计场景，MVP 阶段优先保证完整业务闭环、算法可测试、数据结构可演进、前后端职责清晰。

核心业务闭环：

```text
创建工程 -> 导入 Excel -> 配置工程参数 -> 自动设计 -> 手工调整 -> DXF 导出
```

架构设计重点：

- 支持站点 2.5D 空间模型：平面多边形 + 高度。
- 支持光伏板和支架配置库。
- 支持 Excel 导入、校验和结构化保存。
- 支持自动设计算法独立演进和单元测试。
- 支持 2D 主编辑、3D 查看、DXF 方案图导出。
- MVP 不引入登录、权限、方案版本管理等非核心复杂度。

## 2. 技术栈建议

### 2.1 前端

推荐技术栈：

```text
Next.js + TypeScript + React + Tailwind CSS + Zustand + TanStack Query
```

建议库：

- `Next.js`：前端应用框架，承载工程管理、配置库、设计工作台页面。
- `TypeScript`：提升几何数据、工程数据、接口契约的类型安全。
- `Tailwind CSS`：快速构建浅色系后台/工具型界面。
- `Zustand`：管理设计工作台局部状态，如选中对象、视图模式、编辑状态。
- `TanStack Query`：管理服务端数据请求、缓存和刷新。
- `Konva.js` 或 `PixiJS`：承载 2D 设计画布。
- `Three.js`：承载 3D 查看视图。
- `react-hook-form + zod`：配置表单、工程参数表单和属性面板校验。

2D 画布建议优先使用 `Konva.js`。原因是 MVP 主要是多边形、矩形光伏板、支架点位、拖拽编辑和选择交互，Konva 的对象模型更贴近业务。若后续出现大规模图元性能瓶颈，再评估 PixiJS。

3D 视图建议使用 `Three.js`，只做查看，不承载编辑逻辑。

### 2.2 后端

推荐技术栈：

```text
Go + Gin/Fiber + pgx + sqlc + golang-migrate
```

建议库：

- `Go`：实现 API、Excel 导入、几何计算、自动设计算法、DXF 导出。
- `Gin` 或 `Fiber`：HTTP API 框架，二者都可用。建议 MVP 采用 `Gin`，生态更稳。
- `pgx`：PostgreSQL 驱动。
- `sqlc`：由 SQL 生成类型安全的数据访问代码，减少 ORM 隐式行为。
- `golang-migrate`：数据库迁移。
- `excelize`：解析 Excel。
- `go-geom` 或自定义轻量 geometry 包：表达点、线、多边形等基础几何。
- DXF 导出：优先封装自有 `internal/dxf` 包输出 ASCII DXF 基础实体，避免早期依赖过重。

后端按领域模块分层：

- `api`：HTTP 路由和请求响应 DTO。
- `service`：业务编排。
- `repository`：数据库访问。
- `domain`：核心领域模型。
- `geometry`：几何计算。
- `design`：自动设计算法。
- `importer`：Excel 导入。
- `exporter`：DXF 导出。

### 2.3 数据库

推荐：

```text
PostgreSQL + JSONB
```

MVP 阶段坐标采用站点本地平面坐标，不涉及经纬度和 GIS 空间查询。数据库中建议将坐标以 `jsonb` 保存，格式保持简化 GeoJSON Polygon coordinates，几何计算放在后端算法层。

是否引入 PostGIS：

- MVP 不强制引入。
- 如果后续需要复杂空间查询、CAD/GIS 底图、空间索引、缓冲区计算，可增加 PostGIS。
- 当前设计会保留 `geometry_json` 字段，后续可平滑增加 PostGIS `geometry` 字段。

### 2.4 部署

推荐：

```text
Docker Compose
```

服务组成：

- `web`：Next.js 前端。
- `api`：Go 后端。
- `db`：PostgreSQL。
- `storage`：本地挂载目录，用于保存 DXF 导出文件。

## 3. 系统模块划分

### 3.1 前端模块

- 工程管理模块：工程列表、新建、编辑、复制、删除、查看、导出入口。
- 配置库模块：光伏板配置、支架配置。
- 导入模块：Excel 上传、导入校验结果展示。
- 工程参数模块：安全距离、边界距离、净空配置。
- 自动设计模块：触发自动设计、展示最优方案和候选方案。
- 设计工作台模块：对象树、2D 画布、3D 查看、属性面板。
- DXF 导出模块：触发导出、展示导出文件路径或下载入口。

### 3.2 后端模块

- `project`：工程管理和工程参数。
- `config`：光伏板配置、支架配置、兼容关系。
- `site`：站点边界和存量对象。
- `importer`：Excel 解析和导入校验。
- `geometry`：点、多边形、碰撞、安全距离、净空判断。
- `design`：自动选型、矩阵生成、支架点位生成、候选方案排序。
- `workspace`：用户调整后的光伏板和支架点位保存。
- `exporter`：DXF 方案图导出。

## 4. 数据库表结构设计

### 4.1 通用约定

- 主键使用 `uuid`。
- 金额、长度、宽度、高度、坐标等使用 `numeric(12, 4)`。
- 坐标数组使用 `jsonb`。
- 所有业务表保留 `created_at`、`updated_at`。
- 可删除配置类和工程类数据使用软删除 `deleted_at`。
- 枚举字段先用 `varchar`，避免早期数据库 enum 迁移成本。

### 4.2 projects

工程表。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | uuid | 主键 |
| name | varchar(128) | 工程名称 |
| description | text | 工程描述 |
| status | varchar(32) | 工程状态，MVP 可用 draft/imported/designed/adjusted/exported |
| selected_panel_config_id | uuid null | 自动设计选中的光伏板型号 |
| selected_bracket_config_id | uuid null | 自动设计选中的支架型号 |
| created_at | timestamptz | 创建时间 |
| updated_at | timestamptz | 更新时间 |
| deleted_at | timestamptz null | 删除时间 |

说明：

- 不做用户和权限关联。
- `selected_panel_config_id`、`selected_bracket_config_id` 记录当前最终方案采用的型号，用户调整后仍可沿用。

### 4.3 project_settings

工程级参数表。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| project_id | uuid | 主键，关联 projects.id |
| obstacle_clearance | numeric(12,4) | 不允许跨越对象安全距离，默认 0.5 |
| boundary_clearance | numeric(12,4) | 站点边界安全距离，默认 0.2 |
| overhead_clearance | numeric(12,4) | 跨越对象最小净空，默认 0.2 |
| created_at | timestamptz | 创建时间 |
| updated_at | timestamptz | 更新时间 |

### 4.4 panel_configs

光伏板配置表。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | uuid | 主键 |
| panel_model | varchar(128) | 光伏板型号，唯一 |
| length | numeric(12,4) | 长，单位米 |
| width | numeric(12,4) | 宽，单位米 |
| power | numeric(12,4) null | 功率，选填 |
| manufacturer | varchar(128) null | 厂家，选填 |
| weight | numeric(12,4) null | 重量，选填 |
| created_at | timestamptz | 创建时间 |
| updated_at | timestamptz | 更新时间 |
| deleted_at | timestamptz null | 删除时间 |

约束：

- `panel_model` 唯一。
- `length > 0`。
- `width > 0`。
- 面积不冗余存储，由 `length * width` 计算。

### 4.5 bracket_configs

支架配置表。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | uuid | 主键 |
| bracket_model | varchar(128) | 支架型号，唯一 |
| height | numeric(12,4) | 支架高度，单位米 |
| unit_price | numeric(12,4) null | 单价，MVP 不参与算法 |
| max_matrix_rows | integer null | 最大支撑行数，MVP 不参与算法 |
| max_matrix_columns | integer null | 最大支撑列数，MVP 不参与算法 |
| bracket_type | varchar(64) null | 支架类型，仅展示 |
| created_at | timestamptz | 创建时间 |
| updated_at | timestamptz | 更新时间 |
| deleted_at | timestamptz null | 删除时间 |

约束：

- `bracket_model` 唯一。
- `height > 0 and height <= 5`。

### 4.6 bracket_supported_panels

支架与光伏板兼容关系表。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| bracket_config_id | uuid | 关联 bracket_configs.id |
| panel_config_id | uuid | 关联 panel_configs.id |
| created_at | timestamptz | 创建时间 |

主键：

```text
(bracket_config_id, panel_config_id)
```

### 4.7 site_objects

站点边界和存量对象表。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | uuid | 主键 |
| project_id | uuid | 关联 projects.id |
| object_name | varchar(128) | 对象名称，boundary 表示站点边界 |
| object_type | varchar(64) | 对象类型 |
| geometry_type | varchar(32) | MVP 固定为 Polygon |
| coordinates | jsonb | 简化 GeoJSON Polygon coordinates |
| height | numeric(12,4) | 对象高度 |
| base_height | numeric(12,4) | 底部标高，默认 0 |
| allow_panel_overhead | boolean | 是否允许架空跨越 |
| remark | text null | 备注 |
| import_batch_id | uuid null | 导入批次 |
| created_at | timestamptz | 创建时间 |
| updated_at | timestamptz | 更新时间 |

索引：

- `idx_site_objects_project_id`
- `idx_site_objects_project_type`

说明：

- `boundary` 也保存于此表，`object_type = site_boundary`。
- MVP 通过应用层保证每个工程只有一条 `boundary`。

### 4.8 import_batches

Excel 导入批次表。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | uuid | 主键 |
| project_id | uuid | 关联 projects.id |
| status | varchar(32) | success/failed/partial |
| total_rows | integer | 总行数 |
| valid_rows | integer | 有效行数 |
| invalid_rows | integer | 无效行数 |
| created_at | timestamptz | 创建时间 |

说明：

- 系统不保存 Excel 原文件。
- 只保存解析结果和校验结果。

### 4.9 import_validation_results

导入校验结果表。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | uuid | 主键 |
| import_batch_id | uuid | 关联 import_batches.id |
| row_number | integer null | Excel 行号，全局错误可为空 |
| level | varchar(16) | error/warning |
| code | varchar(64) | 校验错误码 |
| message | text | 错误说明 |
| created_at | timestamptz | 创建时间 |

常见 `code`：

- `BOUNDARY_MISSING`
- `BOUNDARY_DUPLICATED`
- `INVALID_COORDINATES`
- `POLYGON_NOT_CLOSED`
- `POLYGON_SELF_INTERSECTION`
- `OBJECT_OUT_OF_BOUNDARY`
- `REQUIRED_FIELD_MISSING`

### 4.10 design_runs

自动设计运行记录表。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | uuid | 主键 |
| project_id | uuid | 关联 projects.id |
| status | varchar(32) | running/success/failed |
| selected_candidate_id | uuid null | 最优候选方案 |
| summary | jsonb | 运行汇总 |
| error_message | text null | 失败原因 |
| created_at | timestamptz | 创建时间 |
| updated_at | timestamptz | 更新时间 |

说明：

- PRD 不要求自动设计结果作为独立方案版本。
- 该表只记录算法运行和候选结果，最终编辑对象仍落到设计结果表。

### 4.11 design_candidates

自动设计候选方案表。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | uuid | 主键 |
| design_run_id | uuid | 关联 design_runs.id |
| panel_config_id | uuid | 候选光伏板型号 |
| bracket_config_id | uuid | 候选支架型号 |
| panel_count | integer | 光伏板数量 |
| bracket_count | integer | 支架数量 |
| matrix_count | integer | 矩阵数量 |
| total_area | numeric(12,4) | 总铺设面积 |
| score | numeric(18,4) | 排序分值 |
| is_selected | boolean | 是否最优候选 |
| summary | jsonb | 候选方案扩展信息 |
| created_at | timestamptz | 创建时间 |

### 4.12 panel_instances

工程中最终可编辑的单块光伏板实例表。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | uuid | 主键 |
| project_id | uuid | 关联 projects.id |
| design_run_id | uuid null | 来源自动设计运行 |
| design_candidate_id | uuid null | 来源候选方案 |
| panel_config_id | uuid | 光伏板型号 |
| matrix_group_id | uuid null | 自动设计矩阵分组 |
| x | numeric(12,4) | 左下角或基准点 x |
| y | numeric(12,4) | 左下角或基准点 y |
| width | numeric(12,4) | 当前摆放宽度 |
| length | numeric(12,4) | 当前摆放长度 |
| height | numeric(12,4) | 安装高度 |
| orientation | integer | 0 或 90 |
| geometry | jsonb | 光伏板矩形 Polygon coordinates |
| source | varchar(32) | auto/manual |
| created_at | timestamptz | 创建时间 |
| updated_at | timestamptz | 更新时间 |

说明：

- 手工调整只操作单块光伏板，因此需要实例表。
- `matrix_group_id` 用于保留自动设计分组和统计，不作为用户直接编辑对象。

### 4.13 bracket_points

支架点位表。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | uuid | 主键 |
| project_id | uuid | 关联 projects.id |
| design_run_id | uuid null | 来源自动设计运行 |
| design_candidate_id | uuid null | 来源候选方案 |
| bracket_config_id | uuid | 支架型号 |
| matrix_group_id | uuid null | 所属矩阵分组 |
| x | numeric(12,4) | 点位 x |
| y | numeric(12,4) | 点位 y |
| height | numeric(12,4) | 支架高度 |
| source | varchar(32) | auto/manual |
| created_at | timestamptz | 创建时间 |
| updated_at | timestamptz | 更新时间 |

### 4.14 matrix_groups

自动设计矩阵分组表。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | uuid | 主键 |
| project_id | uuid | 关联 projects.id |
| design_run_id | uuid null | 来源自动设计运行 |
| design_candidate_id | uuid null | 来源候选方案 |
| rows | integer | 行数 |
| columns | integer | 列数 |
| orientation | integer | 0 或 90 |
| height | numeric(12,4) | 安装高度 |
| bounding_geometry | jsonb | 矩阵外包 Polygon |
| created_at | timestamptz | 创建时间 |

说明：

- 用户不直接操作矩阵。
- 该表用于统计、DXF 标注和追踪自动设计来源。

### 4.15 dxf_exports

DXF 导出记录表。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | uuid | 主键 |
| project_id | uuid | 关联 projects.id |
| file_path | text | DXF 文件路径 |
| panel_count | integer | 导出时光伏板数量 |
| bracket_count | integer | 导出时支架数量 |
| total_area | numeric(12,4) | 导出时总面积 |
| created_at | timestamptz | 创建时间 |

说明：

- 不保存 DXF 文件内容到数据库。
- 只保存文件路径和导出摘要。

## 5. 后端 API 设计概览

### 5.1 工程

- `GET /api/projects`
- `POST /api/projects`
- `GET /api/projects/:id`
- `PUT /api/projects/:id`
- `DELETE /api/projects/:id`
- `POST /api/projects/:id/copy`
- `GET /api/projects/:id/settings`
- `PUT /api/projects/:id/settings`

### 5.2 配置库

- `GET /api/panel-configs`
- `POST /api/panel-configs`
- `PUT /api/panel-configs/:id`
- `DELETE /api/panel-configs/:id`
- `GET /api/bracket-configs`
- `POST /api/bracket-configs`
- `PUT /api/bracket-configs/:id`
- `DELETE /api/bracket-configs/:id`

### 5.3 导入与站点对象

- `POST /api/projects/:id/import/excel`
- `GET /api/projects/:id/import-batches/:batchId/validation-results`
- `GET /api/projects/:id/site-objects`
- `PUT /api/projects/:id/site-objects/:objectId`

### 5.4 自动设计与工作台

- `POST /api/projects/:id/design-runs`
- `GET /api/projects/:id/design-runs/:runId`
- `GET /api/projects/:id/design-candidates`
- `POST /api/projects/:id/design-candidates/:candidateId/apply`
- `GET /api/projects/:id/workspace`
- `POST /api/projects/:id/panels`
- `PUT /api/projects/:id/panels/:panelId`
- `DELETE /api/projects/:id/panels/:panelId`
- `POST /api/projects/:id/bracket-points`
- `PUT /api/projects/:id/bracket-points/:pointId`
- `DELETE /api/projects/:id/bracket-points/:pointId`

### 5.5 DXF

- `POST /api/projects/:id/dxf-exports`
- `GET /api/projects/:id/dxf-exports`
- `GET /api/dxf-exports/:exportId/download`

## 6. 软件工程目录结构

推荐采用单仓库结构：

```text
pv-design/
  README.md
  AGENTS.md
  docker-compose.yml
  .env.example
  docs/
    prd.md
    requirements-clarifications.md
    task.md
    architecture.md
    change-log.md
    questions.md
  apps/
    web/
      package.json
      next.config.ts
      tsconfig.json
      src/
        app/
          projects/
          configs/
          workspace/
        components/
          layout/
          forms/
          canvas/
          workspace/
        features/
          projects/
          panel-configs/
          bracket-configs/
          imports/
          design/
          dxf/
        lib/
          api/
          geometry/
          stores/
          types/
        styles/
      tests/
  services/
    api/
      go.mod
      cmd/
        api/
          main.go
        migrate/
          main.go
      internal/
        api/
          router.go
          middleware/
          handlers/
        config/
        domain/
          project/
          panel/
          bracket/
          site/
          design/
          export/
        service/
          project/
          config/
          import/
          design/
          workspace/
          export/
        repository/
          db/
          queries/
        geometry/
          point.go
          polygon.go
          intersection.go
          buffer.go
        importer/
          excel/
        designer/
          candidate.go
          matrix.go
          optimizer.go
        exporter/
          dxf/
        storage/
        validation/
      migrations/
      tests/
  packages/
    api-contracts/
      openapi.yaml
  storage/
    exports/
```

### 6.1 前端目录说明

- `apps/web/src/app`：Next.js 路由页面。
- `components`：通用 UI 和工作台组件。
- `features`：按业务功能组织页面逻辑。
- `lib/api`：API client。
- `lib/geometry`：前端画布需要的轻量几何辅助。
- `lib/stores`：Zustand 状态。
- `lib/types`：前端类型定义。

### 6.2 后端目录说明

- `cmd/api`：API 服务启动入口。
- `internal/api`：路由、handler、DTO。
- `internal/domain`：领域模型。
- `internal/service`：业务服务。
- `internal/repository`：数据库访问。
- `internal/geometry`：几何计算核心。
- `internal/importer`：Excel 导入。
- `internal/designer`：自动设计算法。
- `internal/exporter/dxf`：DXF 导出。
- `migrations`：数据库迁移 SQL。

## 7. 自动设计算法落地方案

MVP 算法建议先采用确定性枚举 + 网格扫描策略，保证可解释、可测试。

### 7.1 输入

- 站点边界 Polygon。
- 存量对象 Polygon + height + allow_panel_overhead。
- 工程参数：边界安全距离、不可跨越对象安全距离、跨越净空。
- 光伏板配置库。
- 支架配置库和兼容关系。

### 7.2 处理流程

1. 枚举光伏板型号。
2. 枚举兼容支架型号。
3. 根据支架高度判断可跨越对象。
4. 计算可布放区域：
   - 站点边界按边界安全距离内缩；
   - 不可跨越对象按安全距离外扩后从可布放区域扣除；
   - 可跨越对象不从光伏板投影区域扣除，但支架点位仍不能落入对象 Polygon。
5. 分别尝试 `0° / 90°` 方向。
6. 在可布放区域内生成完整矩形矩阵候选。
7. 为每个矩阵生成四角支架点位。
8. 校验光伏板整体边界、对象安全距离、跨越净空、支架点位。
9. 统计面积、矩阵数量、支架数量。
10. 按优化优先级排序。

### 7.3 排序规则

排序优先级：

```text
total_area DESC
matrix_count ASC
bracket_count ASC
```

如仍相同，可使用稳定排序：

```text
panel_model ASC
bracket_model ASC
created_order ASC
```

## 8. DXF 导出设计

DXF 导出由后端完成，输出 ASCII DXF。

图层：

- `SITE_BOUNDARY`
- `SITE_OBJECTS`
- `PV_PANELS`
- `BRACKET_POINTS`
- `ANNOTATIONS`

实体：

- 站点边界：`LWPOLYLINE`
- 存量对象：`LWPOLYLINE`
- 光伏板：`LWPOLYLINE`
- 支架点位：`POINT` 或小尺寸 `CIRCLE`
- 标注：`TEXT`

导出数据来源：

- `site_objects`
- `panel_instances`
- `bracket_points`
- `projects`
- `panel_configs`
- `bracket_configs`

## 9. 测试策略

### 9.1 后端测试

重点测试：

- Excel 字段解析。
- GeoJSON Polygon 坐标解析。
- boundary 缺失、重复、未闭合、自相交等导入校验。
- 点在多边形内。
- 多边形相交。
- 安全距离处理。
- 跨越净空判断。
- 自动设计候选排序。
- DXF 图层和实体输出。

### 9.2 前端测试

重点测试：

- 工程管理页面。
- 配置库表单。
- 导入校验结果展示。
- 设计工作台对象树和属性面板。
- 光伏板和支架点位增删改查。
- 自动设计结果和候选方案展示。

### 9.3 端到端验收

使用样例 Excel 验证：

```text
创建工程 -> 导入 Excel -> 自动设计 -> 手工调整 -> 导出 DXF
```

## 10. 架构取舍

### 10.1 不在数据库中做复杂几何计算

MVP 坐标是站点本地平面坐标，且算法逻辑与业务规则强相关。几何计算放在 Go 后端更方便测试和演进。数据库先负责持久化。

### 10.2 保留 JSONB 坐标结构

使用 JSONB 保存简化 GeoJSON coordinates，可以保持与 Excel 输入一致，也方便前端直接消费。后续如引入 PostGIS，可增加独立 geometry 字段。

### 10.3 自动设计结果与最终编辑结果分离

自动设计候选保存在 `design_runs` 和 `design_candidates`，最终可编辑结果落到 `panel_instances` 和 `bracket_points`。这符合 PRD 中“自动设计只是用户手工调整输入”的规则。

### 10.4 手工调整不做强制校验

系统允许用户保存不满足自动设计约束的调整结果。后端保存接口只做基础数据格式校验，不做越界、碰撞、安全距离、净空等强制拦截。

## 11. 后续待定问题

当前架构可先落地 MVP。若后续进入详细设计，需要继续确认：

- 是否需要 OpenAPI 作为前后端接口契约的唯一来源。
- 2D 画布最终选择 Konva.js 还是 PixiJS。
- 几何库是自研轻量实现，还是引入成熟 Go geometry 库。
- DXF 点位使用 `POINT` 还是小圆圈 `CIRCLE` 表达更符合用户习惯。
