package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"pv-design/services/api/internal/config"
	"pv-design/services/api/internal/store"
)

type Router struct {
	mux   *http.ServeMux
	cfg   config.Config
	store store.Store
}

func NewRouter(cfg config.Config, dataStore store.Store) http.Handler {
	r := &Router{
		mux:   http.NewServeMux(),
		cfg:   cfg,
		store: dataStore,
	}
	r.routes()
	return withCORS(r.mux)
}

func (r *Router) routes() {
	r.mux.HandleFunc("GET /api/health", r.health)
	r.mux.HandleFunc("GET /api/projects", r.listProjects)
	r.mux.HandleFunc("POST /api/projects", r.createProject)
	r.mux.HandleFunc("GET /api/projects/{id}", r.getProject)
	r.mux.HandleFunc("PUT /api/projects/{id}", r.updateProject)
	r.mux.HandleFunc("DELETE /api/projects/{id}", r.deleteProject)
	r.mux.HandleFunc("POST /api/projects/{id}/copy", r.copyProject)
	r.mux.HandleFunc("GET /api/projects/{id}/settings", r.getProjectSettings)
	r.mux.HandleFunc("PUT /api/projects/{id}/settings", r.updateProjectSettings)

	r.mux.HandleFunc("GET /api/panel-configs", r.listPanelConfigs)
	r.mux.HandleFunc("POST /api/panel-configs", r.createPanelConfig)
	r.mux.HandleFunc("PUT /api/panel-configs/{id}", r.updatePanelConfig)
	r.mux.HandleFunc("DELETE /api/panel-configs/{id}", r.deletePanelConfig)

	r.mux.HandleFunc("GET /api/bracket-configs", r.listBracketConfigs)
	r.mux.HandleFunc("POST /api/bracket-configs", r.createBracketConfig)
	r.mux.HandleFunc("PUT /api/bracket-configs/{id}", r.updateBracketConfig)
	r.mux.HandleFunc("DELETE /api/bracket-configs/{id}", r.deleteBracketConfig)
}

func (r *Router) health(w http.ResponseWriter, req *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
		"env":    r.cfg.AppEnv,
		"time":   time.Now().UTC().Format(time.RFC3339),
	})
}

func (r *Router) listProjects(w http.ResponseWriter, req *http.Request) {
	projects, err := r.store.ListProjects(req.Context())
	respond(w, projects, err)
}

func (r *Router) createProject(w http.ResponseWriter, req *http.Request) {
	var params store.CreateProjectParams
	if !decode(w, req, &params) {
		return
	}
	params.Name = strings.TrimSpace(params.Name)
	if params.Name == "" {
		writeError(w, http.StatusBadRequest, "project name is required")
		return
	}
	project, err := r.store.CreateProject(req.Context(), params)
	respondCreated(w, project, err)
}

func (r *Router) getProject(w http.ResponseWriter, req *http.Request) {
	project, err := r.store.GetProject(req.Context(), req.PathValue("id"))
	respond(w, project, err)
}

func (r *Router) updateProject(w http.ResponseWriter, req *http.Request) {
	var params store.UpdateProjectParams
	if !decode(w, req, &params) {
		return
	}
	params.Name = strings.TrimSpace(params.Name)
	if params.Name == "" {
		writeError(w, http.StatusBadRequest, "project name is required")
		return
	}
	if params.Status == "" {
		params.Status = "draft"
	}
	project, err := r.store.UpdateProject(req.Context(), req.PathValue("id"), params)
	respond(w, project, err)
}

func (r *Router) deleteProject(w http.ResponseWriter, req *http.Request) {
	err := r.store.DeleteProject(req.Context(), req.PathValue("id"))
	respondNoContent(w, err)
}

func (r *Router) copyProject(w http.ResponseWriter, req *http.Request) {
	project, err := r.store.CopyProject(req.Context(), req.PathValue("id"))
	respondCreated(w, project, err)
}

func (r *Router) getProjectSettings(w http.ResponseWriter, req *http.Request) {
	settings, err := r.store.GetProjectSettings(req.Context(), req.PathValue("id"))
	respond(w, settings, err)
}

func (r *Router) updateProjectSettings(w http.ResponseWriter, req *http.Request) {
	var settings store.ProjectSettings
	if !decode(w, req, &settings) {
		return
	}
	if settings.ObstacleClearance < 0 || settings.BoundaryClearance < 0 || settings.OverheadClearance < 0 {
		writeError(w, http.StatusBadRequest, "clearance values must be non-negative")
		return
	}
	updated, err := r.store.UpdateProjectSettings(req.Context(), req.PathValue("id"), settings)
	respond(w, updated, err)
}

func (r *Router) listPanelConfigs(w http.ResponseWriter, req *http.Request) {
	items, err := r.store.ListPanelConfigs(req.Context())
	respond(w, items, err)
}

func (r *Router) createPanelConfig(w http.ResponseWriter, req *http.Request) {
	params, ok := decodePanelParams(w, req)
	if !ok {
		return
	}
	item, err := r.store.CreatePanelConfig(req.Context(), params)
	respondCreated(w, item, err)
}

func (r *Router) updatePanelConfig(w http.ResponseWriter, req *http.Request) {
	params, ok := decodePanelParams(w, req)
	if !ok {
		return
	}
	item, err := r.store.UpdatePanelConfig(req.Context(), req.PathValue("id"), params)
	respond(w, item, err)
}

func (r *Router) deletePanelConfig(w http.ResponseWriter, req *http.Request) {
	err := r.store.DeletePanelConfig(req.Context(), req.PathValue("id"))
	respondNoContent(w, err)
}

func (r *Router) listBracketConfigs(w http.ResponseWriter, req *http.Request) {
	items, err := r.store.ListBracketConfigs(req.Context())
	respond(w, items, err)
}

func (r *Router) createBracketConfig(w http.ResponseWriter, req *http.Request) {
	params, ok := decodeBracketParams(w, req)
	if !ok {
		return
	}
	item, err := r.store.CreateBracketConfig(req.Context(), params)
	respondCreated(w, item, err)
}

func (r *Router) updateBracketConfig(w http.ResponseWriter, req *http.Request) {
	params, ok := decodeBracketParams(w, req)
	if !ok {
		return
	}
	item, err := r.store.UpdateBracketConfig(req.Context(), req.PathValue("id"), params)
	respond(w, item, err)
}

func (r *Router) deleteBracketConfig(w http.ResponseWriter, req *http.Request) {
	err := r.store.DeleteBracketConfig(req.Context(), req.PathValue("id"))
	respondNoContent(w, err)
}

func decodePanelParams(w http.ResponseWriter, req *http.Request) (store.CreatePanelConfigParams, bool) {
	var params store.CreatePanelConfigParams
	if !decode(w, req, &params) {
		return params, false
	}
	params.PanelModel = strings.TrimSpace(params.PanelModel)
	if params.PanelModel == "" {
		writeError(w, http.StatusBadRequest, "panel model is required")
		return params, false
	}
	if params.Length <= 0 || params.Width <= 0 {
		writeError(w, http.StatusBadRequest, "panel length and width must be greater than zero")
		return params, false
	}
	return params, true
}

func decodeBracketParams(w http.ResponseWriter, req *http.Request) (store.CreateBracketConfigParams, bool) {
	var params store.CreateBracketConfigParams
	if !decode(w, req, &params) {
		return params, false
	}
	params.BracketModel = strings.TrimSpace(params.BracketModel)
	if params.BracketModel == "" {
		writeError(w, http.StatusBadRequest, "bracket model is required")
		return params, false
	}
	if params.Height <= 0 || params.Height > 5 {
		writeError(w, http.StatusBadRequest, "bracket height must be greater than zero and less than or equal to 5")
		return params, false
	}
	return params, true
}

func decode(w http.ResponseWriter, req *http.Request, dest any) bool {
	defer req.Body.Close()
	decoder := json.NewDecoder(req.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dest); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return false
	}
	return true
}

func respond(w http.ResponseWriter, payload any, err error) {
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, payload)
}

func respondCreated(w http.ResponseWriter, payload any, err error) {
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, payload)
}

func respondNoContent(w http.ResponseWriter, err error) {
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeStoreError(w http.ResponseWriter, err error) {
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "resource not found")
		return
	}
	writeError(w, http.StatusInternalServerError, err.Error())
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
