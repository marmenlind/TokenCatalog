// Discovery advertises stable agent and API entry points from the configured canonical origin.
package server

import (
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	webview "github.com/marmenlind/TokenCatalog/catalog/web/internal/presentation"
	webrender "github.com/marmenlind/TokenCatalog/catalog/web/internal/render"
	"github.com/marmenlind/TokenCatalog/skills"
	"net/http"
	"net/url"
	"strings"
)

const tokenSkillPath = "/skills/material-tokens/SKILL.md"

//go:embed agent_openapi.json
var agentOpenAPI []byte

func agentDiscoveryPath(path string) bool {
	switch path {
	case "/agents.txt", "/agents.json", "/llms.txt", "/llms-full.txt", "/openapi.json", tokenSkillPath:
		return true
	}
	return false
}

func (server *Server) handleAgentDiscovery(response http.ResponseWriter, request *http.Request) {
	if server.publicOrigin == "" {
		http.Error(response, "Configure serve --public-origin to enable agent discovery.", http.StatusServiceUnavailable)
		return
	}
	response.Header().Set("Cache-Control", "public, max-age=3600")
	origin := server.publicOrigin
	if request.URL.Path == "/openapi.json" {
		var document map[string]any
		if err := json.Unmarshal(agentOpenAPI, &document); err != nil {
			http.Error(response, "Could not build API description.", http.StatusInternalServerError)
			return
		}
		document["servers"] = []map[string]string{{"url": origin}}
		writeJSON(response, http.StatusOK, document)
		return
	}
	if request.URL.Path == "/agents.json" {
		writeJSON(response, http.StatusOK, map[string]any{
			"$schema": "https://agents-txt.com/schema/agents-json/v1.0.json",
			"version": "1.0", "standard": "https://agents-txt.com",
			"site":   map[string]string{"name": "TokenCatalog", "url": origin, "description": "Material Design 3 token references, values, supported contexts and observed changes. An independent site, not a Google service."},
			"skills": []map[string]string{{"url": origin + tokenSkillPath, "description": "Find and read Material Design 3 tokens and their observed change history through public JSON endpoints."}},
		})
		return
	}
	response.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if request.URL.Path == "/agents.txt" {
		_, _ = fmt.Fprintf(response, "# agents.txt\n# Standard: https://agents-txt.com\n# JSON: %s/agents.json\n\nSkills: %s%s\n", origin, origin, tokenSkillPath)
		return
	}
	if request.URL.Path == tokenSkillPath {
		_, _ = fmt.Fprint(response, server.tokenSkill())
		return
	}
	var body strings.Builder
	body.WriteString("# TokenCatalog\n\n> An independent reference for Material Design 3 tokens and observed changes. Not affiliated with Google.\n\n")
	fmt.Fprintf(&body, "Current snapshot: %s. Captured at: %s.\n\n", server.state.CurrentSnapshot.ID, server.state.CurrentSnapshot.CreatedAt)
	body.WriteString("## Read the data\n\n")
	for _, link := range []struct{ label, path, description string }{
		{"Usage guide", tokenSkillPath, "API endpoints, download scopes and interpretation."},
		{"API description", "/openapi.json", "OpenAPI paths, parameters and response schemas."},
		{"API catalog", apiCatalogPath, "API description, usage documentation and health endpoint."},
		{"AI catalog", aiCatalogPath, "API, agent skill and MCP discovery."},
		{"Skills index", skillIndexPath, "Available agent skills and their content digests."},
		{"MCP server card", "/mcp/server-card", "Public MCP transport and supported protocol versions."},
		{"Authentication guide", "/auth.md", "Public access; no credentials or registration needed."},
		{"Subject index", "/api/v1/subjects", "Components and styles with exact page and JSON URLs."},
		{"Snapshots", "/api/v1/releases", "Capture dates and snapshot identifiers."},
		{"Change history", "/api/v1/changes", "All retained observed changes as JSON."},
		{"All tokens", "/downloads/tokens.json?scope=all", "Bulk JSON with every subject and supported context."},
	} {
		fmt.Fprintf(&body, "- [%s](%s%s): %s\n", link.label, origin, link.path, link.description)
	}
	fmt.Fprintf(&body, "- [Page index](%s/sitemap.xml): Canonical HTML pages.\n", server.browserOrigin)
	if request.URL.Path == "/llms.txt" {
		fmt.Fprintf(&body, "- [Full API and agent guide](%s/llms-full.txt): Usage instructions, MCP, Markdown and the subject inventory.\n", origin)
	}
	if request.URL.Path == "/llms-full.txt" {
		body.WriteString("\n" + server.agentGuide() + "\n## Subject inventory\n\n")
		for _, subject := range sortedSubjects(server.state) {
			fmt.Fprintf(&body, "- [%s](%s%s) (%s): [JSON](%s%s?scope=all), %d tokens.\n", subject.Name, origin, webview.SubjectURL(subject), subject.Key.Kind, origin, subjectDownloadURL(subject), len(subject.Tokens))
		}
	}
	_, _ = fmt.Fprint(response, body.String())
}

func (server *Server) agentGuide() string {
	origin := server.publicOrigin
	dtcgGuide := ""
	if server.tokenAssetsDir != "" {
		dtcgGuide = `## DTCG and CSS downloads

Fetch ` + origin + `/downloads/dtcg/light-default/tokens.tokens.json for DTCG 2025.10
values and aliases in the Light, Default contrast, Web, 3P, Static font context.
Fetch tokens.css in the same directory for generated CSS variables and report.json
for context details, omitted values and shapes requiring source extensions.
Other appearance contexts are light-medium, light-high, dark-default, dark-medium
and dark-high. Each file contains one selected context and its dependencies.

`
	}

	return strings.NewReplacer(
		"{{PUBLIC_ORIGIN}}", origin,
		"{{SITEMAP_URL}}", server.browserOrigin+"/sitemap.xml",
		"{{DTCG_DOWNLOADS}}", dtcgGuide,
		"{{MCP_PROTOCOL}}", mcpProtocol,
	).Replace(skills.MaterialGuide)
}

const (
	apiCatalogPath = "/.well-known/api-catalog"
	aiCatalogPath  = "/.well-known/ai-catalog.json"
	skillIndexPath = "/.well-known/agent-skills/index.json"
	mcpCardPath    = "/.well-known/mcp/server-card.json"
	// Allow agent use and search, while declining model training.
	contentSignal = "ai-train=no, search=yes, ai-input=yes"
)

func wellKnownPath(path string) bool {
	switch path {
	case apiCatalogPath, aiCatalogPath, skillIndexPath, mcpCardPath, "/mcp/server-card", "/auth.md":
		return true
	}
	return false
}

func (server *Server) tokenSkill() string {
	return "---\nname: material-tokens\ndescription: Find Material Design 3 token references, values, supported contexts and observed changes using the TokenCatalog public read-only API.\n---\n\n" + server.agentGuide()
}

func (server *Server) handleWellKnown(response http.ResponseWriter, request *http.Request) {
	if server.publicOrigin == "" {
		http.Error(response, "Configure serve --public-origin to enable agent discovery.", http.StatusServiceUnavailable)
		return
	}
	response.Header().Set("Cache-Control", "public, max-age=3600")
	origin := server.publicOrigin
	switch request.URL.Path {
	case apiCatalogPath:
		response.Header().Set("Content-Type", "application/linkset+json")
		writeDiscoveryJSON(response, map[string]any{"linkset": []any{map[string]any{
			"anchor":       origin + "/api/v1/",
			"service-desc": []any{map[string]string{"href": origin + "/openapi.json", "type": "application/json"}},
			"service-doc":  []any{map[string]string{"href": origin + tokenSkillPath, "type": "text/plain"}},
			"status":       []any{map[string]string{"href": origin + "/api/v1/health", "type": "application/json"}},
		}}})
	case skillIndexPath:
		writeJSON(response, http.StatusOK, map[string]any{
			"$schema": "https://schemas.agentskills.io/discovery/0.2.0/schema.json",
			"skills": []any{map[string]string{
				"name": "material-tokens", "type": "skill-md",
				"description": "Find Material Design 3 tokens, references, context-specific values and observed changes.",
				"url":         origin + tokenSkillPath,
				"digest":      fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(server.tokenSkill()))),
			}},
		})
	case aiCatalogPath:
		parsed, _ := url.Parse(origin)
		host := parsed.Hostname()
		entry := func(namespace, name, title, mediaType, path string, queries ...string) any {
			return map[string]any{"identifier": "urn:air:" + host + ":" + namespace + ":" + name,
				"displayName": title, "type": mediaType, "url": origin + path, "representativeQueries": queries}
		}
		writeJSON(response, http.StatusOK, map[string]any{
			"specVersion": "1.0", "host": map[string]string{"displayName": "TokenCatalog", "identifier": origin},
			"entries": []any{
				entry("api", "material-tokens", "TokenCatalog API", "application/json", "/openapi.json", "Find Material Design 3 component tokens", "Download all style tokens", "Compare observed token changes"),
				entry("skill", "material-tokens", "Read Material Design 3 tokens", "text/plain", tokenSkillPath, "How do I read token references?", "How do I choose a token context?"),
				entry("server", "material-tokens", "TokenCatalog MCP server", "application/mcp-server-card+json", "/mcp/server-card", "Find tokens for a Material Design 3 component", "Read the latest token changes"),
			},
		})
	case mcpCardPath, "/mcp/server-card":
		card := server.mcpCard()
		if request.URL.Path == mcpCardPath {

			card["serverInfo"] = server.mcpInfo()
			card["transport"] = map[string]string{"type": "streamable-http", "endpoint": origin + "/mcp"}
			card["capabilities"] = map[string]any{"tools": map[string]bool{"listChanged": false}}
		}
		writeJSON(response, http.StatusOK, card)
	case "/auth.md":
		response.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		fmt.Fprintf(response, "# TokenCatalog auth.md\n\n## Access for agents\n\nTokenCatalog is a public, read-only Material Design 3 token reference. Agents need no registration, account, API key, access token, or cookies. No credentials are issued.\n\nUse GET requests to %s/api/v1/subjects and follow each subject's jsonUrl. Read %s/openapi.json for the full API. MCP clients can connect to %s/mcp using Streamable HTTP without authentication.\n\nThere is no OAuth authorization server, protected resource, or agent registration endpoint. OAuth discovery and agent_auth metadata are therefore not published.\n", origin, origin, origin)
	}
}

func (server *Server) handleForAgents(response http.ResponseWriter, request *http.Request) {
	if server.publicOrigin == "" {
		http.NotFound(response, request)
		return
	}
	prompt := "Use TokenCatalog at " + server.publicOrigin + " for the Material Design 3 tokens needed for this task. Read " + server.publicOrigin + tokenSkillPath + ", find the relevant components or styles, and fetch their token data. Choose the supported contexts needed for this task and preserve token references."
	if err := server.renderHTML(response, request, webrender.ForAgentsPage(prompt, server.publicOrigin+"/mcp")); err != nil {
		http.Error(response, "Could not render agent setup.", http.StatusInternalServerError)
	}
}
