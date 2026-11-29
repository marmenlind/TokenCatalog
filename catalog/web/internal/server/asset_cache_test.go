// Integration checks for delivery.
package server

import (
	"encoding/xml"
	webassets "github.com/marmenlind/TokenCatalog/catalog/web/assets"
	"io/fs"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestVersionedAssetsAreCachedAndRevalidated(t *testing.T) {
	for _, name := range []string{"tool-foundry.svg", "tool-motion.svg", "tool-carousel-lab.svg", "site.css", "site.js", "app.css", "token-table.css", "theme.js", "token-table.js", "prefetch.js", "agent-handoff.js", "htmx.min.js", "htmx-2-compat.min.js", "hx-head.min.js", "hx-preload.min.js", "logo.png", "logo-250x250.png", "logo-250x250.webp", "logo.svg"} {
		t.Run(name, func(t *testing.T) {
			response := httptest.NewRecorder()
			handleStaticAsset(response, httptest.NewRequest("GET", webassets.StaticURL(name), nil))
			if response.Code != 200 || response.Header().Get("Cache-Control") != "public, max-age=31536000, immutable" {
				t.Fatalf("versioned asset is not cacheable: %d %v", response.Code, response.Header())
			}
			if strings.HasSuffix(name, ".svg") {
				var document struct{ XMLName xml.Name }
				if err := xml.Unmarshal(response.Body.Bytes(), &document); err != nil {
					t.Fatalf("browser image must be valid SVG XML: %v", err)
				}
				if document.XMLName.Local != "svg" || document.XMLName.Space != "http://www.w3.org/2000/svg" {
					t.Fatal("image is not an SVG document")
				}
			}
			etag := response.Header().Get("ETag")
			request := httptest.NewRequest("GET", "/static/"+name, nil)
			request.Header.Set("If-None-Match", "W/"+etag)
			response = httptest.NewRecorder()
			handleStaticAsset(response, request)
			if response.Code != 304 || response.Body.Len() != 0 || response.Header().Get("Cache-Control") != "public, max-age=0, must-revalidate" {
				t.Fatal("bare URL should revalidate without transferring the file again")
			}
		})
	}
}

func TestNewContentInvalidatesOldAssetVersion(t *testing.T) {
	oldVersion := webassets.AssetVersion([]byte("old CSS"))
	newContent := []byte("new CSS")
	request := httptest.NewRequest("GET", "/theme.css?v="+oldVersion, nil)
	request.Header.Set("If-None-Match", `"`+oldVersion+`"`)
	response := httptest.NewRecorder()
	serveCachedAsset(response, request, "theme.css", newContent)
	if response.Code != 200 || response.Body.String() != string(newContent) || strings.Contains(response.Header().Get("Cache-Control"), "immutable") {
		t.Fatal("an old URL must not permanently cache new content")
	}
	request = httptest.NewRequest("GET", "/theme.css?v="+webassets.AssetVersion(newContent), nil)
	response = httptest.NewRecorder()
	serveCachedAsset(response, request, "theme.css", newContent)
	if !strings.Contains(response.Header().Get("Cache-Control"), "immutable") {
		t.Fatal("matching theme version should be cached like a static stylesheet")
	}
}

func TestMissingAssetsAreNotCached(t *testing.T) {
	response := httptest.NewRecorder()
	handleStaticAsset(response, httptest.NewRequest("GET", "/static/missing.css?v=old", nil))
	if response.Code != 404 || response.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("do not cache asset errors")
	}
}

func TestAssetVersionTracksContent(t *testing.T) {
	content, err := fs.ReadFile(webassets.WebStaticFiles, "app.css")
	if err != nil {
		t.Fatal(err)
	}
	if webassets.StaticURL("app.css") != "/static/app.css?v="+webassets.AssetVersion(content) || webassets.AssetVersion(content) == webassets.AssetVersion(append(content, '\n')) {
		t.Fatal("asset URL must change automatically when its contents change")
	}
}
