package server

import (
	"encoding/json"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/marmenlind/TokenCatalog/catalog/usage"
	webview "github.com/marmenlind/TokenCatalog/catalog/web/internal/presentation"
	"github.com/marmenlind/TokenCatalog/forge/site"
	"github.com/marmenlind/TokenCatalog/source/publish"
)

type Server struct {
	deliveryCSS              *cssDelivery
	exportIndexOnce          sync.Once
	exportSelectionIndex     *exportIndex
	changeSearchIndexOnce    sync.Once
	changeSearchIndexData    []byte
	changeSearchIndexVersion string
	subjectChangeDataCache   sync.Map
	shellVersionOnce         sync.Once
	shellVersionHash         string
	navigation               []site.Section
	illustrations        map[string]webview.Illustration
	motionURL            string
	motionLabURL         string
	thumbnailMu          sync.Mutex
	thumbnails           map[string]webview.ComponentCase
	previewMu            sync.Mutex
	previewFiles         map[string][]webview.ComponentCase
	usage                *usage.Store
	publicOrigin         string
	basePath             string
	browserOrigin        string
	state                publish.PublishedState
	cssValues            map[string]map[string]string
	tokenAssetsDir       string
	downloadsDir         string
	themeCSS             string
	themeBundles         map[string][]byte
	themeError           error
}

type subjectSummary struct {
	Kind                 publish.SubjectKind `json:"kind"`
	Slug                 string              `json:"slug"`
	Name                 string              `json:"name"`
	TokenCount           int                 `json:"tokenCount"`
	LifecycleNoticeCount int                 `json:"lifecycleNoticeCount"`
	SourcePageURLs       []string            `json:"sourcePageUrls"`
	URL                  string              `json:"url"`
	JSONURL              string              `json:"jsonUrl"`
}

type componentListResponse struct {
	PublicationID string               `json:"publicationId"`
	Snapshot      publish.SnapshotView `json:"snapshot"`
	Subjects      []subjectSummary     `json:"subjects"`
}

type healthResponse struct {
	Status        string `json:"status"`
	PublicationID string `json:"publicationId"`
	SnapshotID    string `json:"snapshotId"`
}

type releasesResponse struct {
	PublicationID string                 `json:"publicationId"`
	Current       publish.SnapshotView   `json:"current"`
	Snapshots     []publish.SnapshotView `json:"snapshots"`
}

type changesResponse struct {
	PublicationID string               `json:"publicationId"`
	Snapshot      publish.SnapshotView `json:"snapshot"`
	Subject       string               `json:"subject,omitempty"`
	Changes       []publish.ChangeView `json:"changes"`
}

func New(state publish.PublishedState, downloadsDir string) *Server {
	css, err := publicationTheme(state)
	return &Server{navigation: SiteNavigation(state), motionURL: site.MotionLabPath, motionLabURL: site.CarouselPlaygroundPath, state: state, downloadsDir: downloadsDir, themeCSS: css, themeError: err}
}

func (server *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /for-agents", server.handleForAgents)
	mux.HandleFunc("GET /tools", server.handleTools)
	mux.HandleFunc("GET /illustrations/index.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Robots-Tag", "noindex")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(server.IllustrationJobs())
	})
	mux.HandleFunc("GET /illustrations/render/{path...}", server.handleIllustrationRender)
	mux.HandleFunc("GET /previews/scenes/{name}", server.handleScenePreview)
	mux.HandleFunc("GET /illustrations/images/{file}", server.handleIllustrationFile)
	mux.HandleFunc("GET /sitemap.xml", server.handleSitemap)
	mux.HandleFunc("GET /sitemap.css", handleSitemapCSS)
	mux.HandleFunc("GET /robots.txt", server.handleRobots)
	mux.HandleFunc("GET /agents.txt", server.handleAgentDiscovery)
	mux.HandleFunc("GET /agents.json", server.handleAgentDiscovery)
	mux.HandleFunc("GET /openapi.json", server.handleAgentDiscovery)
	mux.HandleFunc("GET /llms.txt", server.handleAgentDiscovery)
	mux.HandleFunc("GET /llms-full.txt", server.handleAgentDiscovery)
	mux.HandleFunc("GET /skills/material-tokens/SKILL.md", server.handleAgentDiscovery)
	for _, discoveryPath := range []string{apiCatalogPath, aiCatalogPath, skillIndexPath, mcpCardPath, "/mcp/server-card", "/auth.md"} {
		mux.HandleFunc("GET "+discoveryPath, server.handleWellKnown)
	}
	mux.HandleFunc("GET /theme.css", server.handleTheme)
	mux.HandleFunc("GET /themes/{name}", server.handleThemeBundle)
	mux.HandleFunc("GET /api/v1/health", server.handleHealth)
	mux.HandleFunc("GET /api/v1/releases", server.handleReleases)
	mux.HandleFunc("GET /api/v1/changes", server.handleChanges)
	mux.HandleFunc("GET /api/v1/components", server.handleComponents)
	mux.HandleFunc("GET /api/v1/subjects", server.handleComponents)
	mux.HandleFunc("GET /api/v1/components/{slug...}", server.handleComponent)
	mux.HandleFunc("GET /static/", handleStaticAsset)
	mux.HandleFunc("GET /downloads/dtcg/{variant}/{file}", server.handleDTCGDownload)
	mux.HandleFunc("GET /download", server.handleDownloadPage)
	mux.HandleFunc("GET /downloads/export/options", server.handleExportDialog)
	mux.HandleFunc("GET /downloads/export/summary", server.handleExportDialogSummary)
	mux.HandleFunc("GET /downloads/export", server.handleSelectedExport)
	mux.HandleFunc("GET /downloads/{path...}", server.handleDownload)
	mux.HandleFunc("GET /", server.handleOverview)
	mux.HandleFunc("GET /changes", server.handleGlobalChanges)
	mux.HandleFunc("GET /changes/search-index.json", server.handleChangeSearchIndex)
	mux.HandleFunc("GET /components", server.handleOverview)
	mux.HandleFunc("GET /components/{slug...}", server.handleHTMLSubject)
	mux.HandleFunc("GET /styles", server.handleOverview)
	mux.HandleFunc("GET /styles/{slug...}", server.handleHTMLSubject)
	cachedMux := cacheResponses(mux)
	handler := http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {

		if (request.Method == http.MethodGet || request.Method == http.MethodHead) && request.URL.Path != "/" && !strings.HasSuffix(request.URL.Path, "/sets/") && strings.HasSuffix(request.URL.Path, "/") && (strings.HasPrefix(request.URL.Path, "/components/") || strings.HasPrefix(request.URL.Path, "/styles/") || request.URL.Path == "/changes/" || request.URL.Path == "/for-agents/" || request.URL.Path == "/tools/") {
			target := strings.TrimRight(request.URL.Path, "/")
			if request.URL.RawQuery != "" {
				target += "?" + request.URL.RawQuery
			}
			http.Redirect(response, request, target, http.StatusPermanentRedirect)
			return
		}
		response.Header().Set("Content-Signal", contentSignal)
		publicData := strings.HasPrefix(request.URL.Path, "/api/") || strings.HasPrefix(request.URL.Path, "/downloads/") || agentDiscoveryPath(request.URL.Path) || wellKnownPath(request.URL.Path)
		if publicData {
			response.Header().Set("Access-Control-Allow-Origin", "*")
			response.Header().Set("Access-Control-Allow-Methods", "GET, HEAD, OPTIONS")
			if request.Method == http.MethodOptions {
				response.WriteHeader(http.StatusNoContent)
				return
			}
		}
		if server.publicOrigin != "" {
			response.Header().Add("Link", server.baseLinks(`</agents.json>; rel="describedby"; type="application/json", </llms.txt>; rel="describedby"; type="text/plain", </openapi.json>; rel="service-desc"; type="application/json", </.well-known/api-catalog>; rel="api-catalog"; type="application/linkset+json", </.well-known/ai-catalog.json>; rel="ai-catalog"; type="application/json"`))
		}
		if strings.HasPrefix(request.URL.Path, "/api/") || strings.HasPrefix(request.URL.Path, "/downloads/") {
			response.Header().Set("X-Robots-Tag", "noindex")
		}
		if request.URL.Path == "/mcp" {
			response.Header().Set("X-Robots-Tag", "noindex")
			server.handleMCP(response, request)
			return
		}
		if server.serveDeliveryCSS(response, request) {
			return
		}
		cachedMux.ServeHTTP(response, request)
	})
	return server.mount(server.observe(handler))
}

func (server *Server) handleHealth(response http.ResponseWriter, _ *http.Request) {
	writeJSON(response, http.StatusOK, healthResponse{
		Status:        "ok",
		PublicationID: server.state.PublicationID,
		SnapshotID:    server.state.CurrentSnapshot.ID,
	})
}

func (server *Server) handleReleases(response http.ResponseWriter, _ *http.Request) {
	writeJSON(response, http.StatusOK, releasesResponse{
		PublicationID: server.state.PublicationID,
		Current:       server.state.CurrentSnapshot,
		Snapshots:     server.state.Snapshots,
	})
}

func (server *Server) handleComponents(response http.ResponseWriter, _ *http.Request) {
	subjects := make([]subjectSummary, 0, len(server.state.Subjects))
	for _, subject := range server.state.Subjects {
		subjects = append(subjects, subjectSummary{
			Kind:                 subject.Key.Kind,
			Slug:                 subject.Key.Slug,
			Name:                 subject.Name,
			TokenCount:           len(subject.Tokens),
			LifecycleNoticeCount: len(subject.LifecycleNotices),
			SourcePageURLs:       append([]string(nil), subject.SourcePageURLs...),
			URL:                  server.publicOrigin + webview.SubjectURL(subject),
			JSONURL:              server.publicOrigin + subjectDownloadURL(subject) + "?scope=all",
		})
	}
	sort.Slice(subjects, func(i, j int) bool {
		if subjects[i].Kind == subjects[j].Kind {
			return subjects[i].Slug < subjects[j].Slug
		}
		return subjects[i].Kind < subjects[j].Kind
	})
	writeJSON(response, http.StatusOK, componentListResponse{
		PublicationID: server.state.PublicationID,
		Snapshot:      server.state.CurrentSnapshot,
		Subjects:      subjects,
	})
}

func (server *Server) handleComponent(response http.ResponseWriter, request *http.Request) {
	slug := request.PathValue("slug")
	if strings.HasSuffix(slug, "/changes") {
		server.writeSubjectChanges(response, request, strings.TrimSuffix(slug, "/changes"))
		return
	}
	matches := make([]publish.SubjectView, 0, 1)
	for key, subject := range server.state.Subjects {
		if key.Slug == slug {
			matches = append(matches, subject)
		}
	}
	if len(matches) == 0 {
		http.NotFound(response, request)
		return
	}
	if len(matches) > 1 {
		http.Error(response, "subject slug is ambiguous", http.StatusConflict)
		return
	}
	writeJSON(response, http.StatusOK, matches[0].PublicDocument(server.state.CurrentSnapshot.CreatedAt))
}

func (server *Server) handleChanges(response http.ResponseWriter, _ *http.Request) {
	changes := server.state.Changes
	if changes == nil {
		changes = []publish.ChangeView{}
	}
	writeJSON(response, http.StatusOK, changesResponse{
		PublicationID: server.state.PublicationID,
		Snapshot:      server.state.CurrentSnapshot,
		Changes:       changes,
	})
}

func (server *Server) writeSubjectChanges(response http.ResponseWriter, request *http.Request, subject string) {
	changes := make([]publish.ChangeView, 0)
	for _, change := range server.state.Changes {
		if change.Subject == subject {
			changes = append(changes, change)
		}
	}
	if len(changes) == 0 {
		http.NotFound(response, request)
		return
	}
	writeJSON(response, http.StatusOK, changesResponse{
		PublicationID: server.state.PublicationID,
		Snapshot:      server.state.CurrentSnapshot,
		Subject:       subject,
		Changes:       changes,
	})
}

func (server *Server) handleDownload(response http.ResponseWriter, request *http.Request) {
	response.Header().Set("Cache-Control", "public, no-cache")
	relativePath := request.PathValue("path")
	if relativePath == "tokens.json" && (request.URL.Query().Has("scope") || server.downloadsDir == "") {
		server.handleCollectionDownload(response, request)
		return
	}
	if !safeDownloadPath(relativePath) {
		http.NotFound(response, request)
		return
	}
	if request.URL.Query().Has("scope") {
		server.handleTokenDownload(response, request, relativePath)
		return
	}
	if server.downloadsDir == "" {
		http.NotFound(response, request)
		return
	}
	filePath := filepath.Join(server.downloadsDir, filepath.FromSlash(relativePath))
	info, err := os.Stat(filePath)
	if err != nil || info.IsDir() {
		http.NotFound(response, request)
		return
	}
	if strings.HasSuffix(relativePath, ".json") {
		response.Header().Set("Content-Disposition", "attachment")
	}
	http.ServeFile(response, request, filePath)
}

func safeDownloadPath(relativePath string) bool {
	if relativePath == "" || strings.Contains(relativePath, `\`) || path.IsAbs(relativePath) {
		return false
	}
	cleaned := path.Clean(relativePath)
	return cleaned == relativePath && cleaned != "." && cleaned != ".." && !strings.HasPrefix(cleaned, "../")
}

func writeJSON(response http.ResponseWriter, status int, value any) {
	response.Header().Set("Content-Type", "application/json; charset=utf-8")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(value)
}
