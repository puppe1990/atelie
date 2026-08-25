package tiktokads

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSandbox_reportUsesMarketingAPIMetrics(t *testing.T) {
	rows, err := Sandbox{}.IntegratedReport(context.Background(), Auth{}, "2026-08-18", "2026-08-25")
	if err != nil || len(rows) != 1 {
		t.Fatalf("%v err=%v", rows, err)
	}
	if rows[0].Dimensions.CampaignID == "" || rows[0].Metrics.Spend != "200.00" {
		t.Fatalf("%+v", rows[0])
	}
}

func TestOfficial_parsesIntegratedReportEnvelope(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/open_api/v1.3/report/integrated/get/" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"code":0,"message":"OK","data":{"list":[{"dimensions":{"campaign_id":"c1","campaign_name":"Spark"},"metrics":{"spend":"10.00","total_complete_payment":"40.00"}}]}}`))
	}))
	t.Cleanup(srv.Close)
	api := Official{Config: Config{APIBase: srv.URL}, HTTP: srv.Client()}
	rows, err := api.IntegratedReport(context.Background(), Auth{AdvertiserID: "1", AccessToken: "t"}, "2026-08-18", "2026-08-25")
	if err != nil || len(rows) != 1 || rows[0].Metrics.TotalCompletePayment != "40.00" {
		t.Fatalf("%v err=%v", rows, err)
	}
}
