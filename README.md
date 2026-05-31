# pv-design

PV design based on operator site survey data.

## Project

This repository contains the MVP implementation for a PV panel automatic design system.

Core workflow:

```text
Create project -> Import Excel -> Configure parameters -> Auto design -> Manual adjustment -> Export DXF
```

## Structure

```text
apps/web        Next.js frontend
services/api    Go backend API
docs            Product, architecture, and task documents
storage/exports DXF export output directory
```

## Local Development

Copy environment variables:

```bash
cp .env.example .env
```

Start with Docker Compose:

```bash
docker compose up --build
```

Expected URLs:

```text
Frontend: http://localhost:3000
API:      http://localhost:8080/api/health
```

## Backend

```bash
cd services/api
go test ./...
go run ./cmd/api
```

## Frontend

```bash
cd apps/web
npm install
npm run dev
```
