package web

import (
	"encoding/json"
	"github.com/marmenlind/TokenCatalog/source/publish"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTokenResponseCountsMatchRenderedDefaultAndSelectedTables(t *testing.T) {
	key := publish.SubjectKey{Kind: publish.SubjectComponent, Slug: "buttons"}
	values := []publish.TokenValueView{{Value: json.RawMessage(`{"numeric":1}`)}}
	subject := publish.SubjectView{Key: key, Name: "Buttons", Tokens: []publish.TokenView{
		{SourceName: "md.comp.button.outlined.icon.opacity", Category: "COLOR", Values: values},
		{SourceName: "md.comp.button.outlined.container.opacity", Category: "COLOR", Values: values},
		{SourceName: "md.comp.button.filled.icon.opacity", Category: "COLOR", Values: values},
	}}
	state := publish.PublishedState{Subjects: map[publish.SubjectKey]publish.SubjectView{key: subject}}
	counts := TokenResponseCounts(state)
	server := New(state, "")
	if err := server.SetPublicOrigin("https://tokens.example/md3"); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/components/buttons", "/components/buttons/sets/button/color/outlined", "/components/buttons/sets/all"} {
		response := httptest.NewRecorder()
		server.Handler().ServeHTTP(response, httptest.NewRequest("GET", "/md3"+path+"?view=table", nil))
		if response.Code != 200 {
			t.Fatalf("%s: %d %s", path, response.Code, response.Body.String())
		}
		rows := strings.Count(response.Body.String(), `class="tokens-token-source-name"`)
		if rows == 0 || counts[path] != int64(rows) {
			t.Fatalf("%s: estimated %d but rendered %d rows", path, counts[path], rows)
		}
	}
	if counts["/downloads/tokens.json"] != 3 || counts["/downloads/component/buttons.json"] != 3 || counts["/api/v1/components/buttons"] != 3 {
		t.Fatal(counts)
	}
	if counts["/components/buttons"] >= counts["/components/buttons/sets/all"] {
		t.Fatal("default page inflated to whole-subject token count")
	}
}
