package usage

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func historyMonth(from time.Time) Traffic {
	result := Traffic{Host: "tokencatalog.dev"}
	for i := 0; i < 30; i++ {
		day := TrafficDay{Date: from.AddDate(0, 0, i).Format("2006-01-02"), Requests: 2, Visits: 1, Views: 1, HTMLViews: 1, Bytes: 100, Sampled: true, Delivery: TokenDelivery{Tokens: 10}}
		if i%2 == 1 {
			day.HTMLViews, day.MarkdownViews = 0, 1
		}
		result.addDay(day)
	}
	return result
}

func TestCloudflareHistoryPersistsWithoutDoubleCountingOrFillingGaps(t *testing.T) {
	dir := t.TempDir()
	from, until := CompletedPeriod(time.Now(), 30)
	store, err := Open(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	traffic := historyMonth(from)
	if err := store.SaveCloudflare("zone-a", traffic, from, until); err != nil {
		t.Fatal(err)
	}
	traffic.Days[0].Requests = 7
	if err := store.SaveCloudflare("zone-a", traffic, from, until); err != nil {
		t.Fatal(err)
	}
	store.Close()
	store, err = Open(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	retained, err := store.CloudflarePeriod("zone-a", traffic.Host, from, until)
	if err != nil || retained == nil {
		t.Fatalf("history lost after reopening: %v", err)
	}
	if retained.Requests != 65 || retained.HTMLViews != 15 || retained.MarkdownViews != 15 || retained.Delivery.Tokens != 300 || retained.Bytes != 3000 || !retained.Sampled {
		t.Fatalf("overlap added twice or lost daily metrics: %+v", retained)
	}
	for _, scope := range [][2]string{{"zone-b", traffic.Host}, {"zone-a", "other.example"}} {
		other, err := store.CloudflarePeriod(scope[0], scope[1], from, until)
		if err != nil || other != nil {
			t.Fatal("mixed history from different scopes", err)
		}
	}
	if err := store.SaveCloudflare("zone-a", traffic, from.Add(time.Hour), until); err == nil {
		t.Fatal("partial day accepted")
	}
	traffic.Days[0].Requests = 99
	traffic.Days[29].Date = "wrong"
	if err := store.SaveCloudflare("zone-a", traffic, from, until); err == nil {
		t.Fatal("incomplete fetch accepted")
	}
	retained, err = store.CloudflarePeriod("zone-a", traffic.Host, from, until)
	if err != nil || retained == nil || retained.Requests != 65 {
		t.Fatal("failed save changed retained days", err)
	}
	if _, err := store.db.Exec("DELETE FROM cloudflare_days WHERE day=?", from.AddDate(0, 0, 10).Format("2006-01-02")); err != nil {
		t.Fatal(err)
	}
	retained, err = store.CloudflarePeriod("zone-a", traffic.Host, from, until)
	if err != nil || retained != nil {
		t.Fatal("missing day treated as zero", err)
	}
	if err := store.expire(until.AddDate(0, 0, CloudflareRetentionDays+1)); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := store.db.QueryRow("SELECT count(*) FROM cloudflare_days").Scan(&count); err != nil || count != 0 {
		t.Fatal("history retention failed", err, count)
	}
}

func TestCloudflareFetchUsesRetainedMonthlyComparison(t *testing.T) {
	dir := t.TempDir()
	store, err := Open(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	from, until := CompletedPeriod(time.Now(), 30)
	zone := strings.Repeat("a", 32)
	if err := store.SaveCloudflare(zone, historyMonth(from.AddDate(0, 0, -30)), from.AddDate(0, 0, -30), from); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input struct{ Query string }
		json.NewDecoder(r.Body).Decode(&input)
		if strings.Contains(input.Query, "settings") {
			fmt.Fprint(w, allowedSettings)
			return
		}
		if strings.Contains(input.Query, "previousTraffic:") {
			t.Error("queried expired Cloudflare history")
		}
		if !strings.Contains(input.Query, "dimensions { date clientRequestPath }") {
			t.Error("token estimate lacks day dimension")
		}
		fmt.Fprintf(w, `{"data":{"viewer":{"zones":[{"traffic":[{"count":12,"avg":{"sampleInterval":2},"sum":{"visits":5},"dimensions":{"date":%q,"edgeResponseContentTypeName":"html","clientRequestHTTPMethodName":"GET","edgeResponseStatus":200}}],"pages":[],"content":[{"count":2,"dimensions":{"date":%q,"clientRequestPath":"/tokens"}}]}]}}}`, from.Format("2006-01-02"), from.Format("2006-01-02"))
	}))
	defer server.Close()
	result, err := (Cloudflare{Token: "secret", Zone: zone, Host: "tokencatalog.dev", History: store, TokenCounts: map[string]int64{"/tokens": 5}, Client: &http.Client{Transport: edgeTransport{server.Client(), server.URL}}}).Fetch(context.Background(), from, until)
	if err != nil {
		t.Fatal(err)
	}
	if result.Previous == nil || result.Previous.Requests != 60 || result.Previous.Delivery.Tokens != 300 {
		t.Fatalf("retained baseline not used: %+v", result.Previous)
	}
	store.Close()
	store, err = Open(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	retained, err := store.CloudflarePeriod(zone, result.Host, from, until)
	if err != nil || retained == nil {
		t.Fatal("live fetch not retained", err)
	}
	if retained.Requests != 12 || retained.Views != 12 || retained.Visits != 5 || retained.Delivery.Tokens != 10 || len(retained.Days) != 30 {
		t.Fatalf("incorrect retained metrics: %+v", retained)
	}
}
