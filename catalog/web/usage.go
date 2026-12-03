package web

import (
	webview "github.com/marmenlind/TokenCatalog/catalog/web/internal/presentation"
	"github.com/marmenlind/TokenCatalog/source/publish"
)

// TokenResponseCounts models the current default responses, including the table
// actually selected by an HTML page. Analytics does not expose query filters on
// Free zones, so traffic-weighted counts remain an estimate.
func TokenResponseCounts(state publish.PublishedState) map[string]int64 {
	counts := map[string]int64{}
	var collection int64
	for _, subject := range state.Subjects {
		sets := webview.TokenSets(subject)
		counts[webview.SubjectURL(subject)] = int64(len(webview.DefaultTokenSet(subject, sets).SourceTokens))
		for _, set := range append(sets, webview.AllTokenSet(subject)) {
			counts[webview.TokenSetURL(subject, set)] = int64(len(set.SourceTokens))
		}
		count := int64(len(subject.Tokens))
		collection += count
		counts["/downloads/"+string(subject.Key.Kind)+"/"+subject.Key.Slug+".json"] = count
		if subject.Key.Kind == publish.SubjectComponent {
			counts["/api/v1/components/"+subject.Key.Slug] = count
		}
	}
	counts["/downloads/tokens.json"] = collection
	return counts
}
