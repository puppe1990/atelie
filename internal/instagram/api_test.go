package instagram

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSandbox_publishReturnsGraphMediaID(t *testing.T) {
	c, err := Sandbox{}.CreateMedia(context.Background(), Auth{}, "caption", "https://example.com/a.jpg")
	if err != nil || c.ID == "" {
		t.Fatalf("%+v err=%v", c, err)
	}
	pub, err := Sandbox{}.PublishMedia(context.Background(), Auth{}, c.ID)
	if err != nil || pub.ID == "" || pub.Permalink == "" {
		t.Fatalf("%+v err=%v", pub, err)
	}
}

func TestOfficial_parsesMediaPublish(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/17841405822304914/media_publish" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"id":"17920238422030506"}`))
	}))
	t.Cleanup(srv.Close)
	api := Official{Config: Config{GraphBase: srv.URL}, HTTP: srv.Client()}
	pub, err := api.PublishMedia(context.Background(), Auth{IGUserID: "17841405822304914", AccessToken: "t"}, "17889455560051444")
	if err != nil || pub.ID != "17920238422030506" {
		t.Fatalf("%+v err=%v", pub, err)
	}
}
