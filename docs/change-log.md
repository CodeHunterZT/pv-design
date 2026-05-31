# Change Log

## 2026-06-01

- 新增 `docs/task.md`，记录项目目标理解、开发计划和 MVP 任务清单。
- 新增 `docs/architecture.md`，记录技术栈建议、数据库表结构、工程目录结构和关键架构取舍。
- 初始化项目工程骨架，新增 Next.js 前端、Go 后端 API、Docker Compose、环境变量示例、数据库迁移、基础几何包与单元测试。
- 更新 `README.md` 和 `docs/task.md`，记录当前开发进度。
- 安装并验证 Go 开发环境，使用 Go 1.26.3 运行 `gofmt` 和 `go test ./...`，后端测试通过。
- 新增后端 PostgreSQL 连接、工程管理 API、工程参数 API、光伏板配置 API、支架配置 API 和支架/光伏板兼容关系维护。
- 补充后端 API handler 测试，覆盖工程创建、光伏板尺寸校验、光伏板面积计算和支架高度校验。
