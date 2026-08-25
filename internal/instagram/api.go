package instagram

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"
)

type Auth struct {
	IGUserID    string
	AccessToken string
	Connected   bool
}

type Container struct {
	ID string `json:"id"`
}

type PublishedMedia struct {
	ID        string `json:"id"`
	Permalink string `json:"permalink"`
	Caption   string `json:"caption"`
}

type API interface {
	CreateMedia(ctx context.Context, auth Auth, caption, imageURL string) (Container, error)
	PublishMedia(ctx context.Context, auth Auth, creationID string) (PublishedMedia, error)
}

type Config struct {
	AppID     string
	AppSecret string
	GraphBase string
}

func LoadConfig() Config {
	return Config{
		AppID:     os.Getenv("INSTAGRAM_APP_ID"),
		AppSecret: os.Getenv("INSTAGRAM_APP_SECRET"),
		GraphBase: envOr("INSTAGRAM_GRAPH_BASE", "https://graph.facebook.com/v21.0"),
	}
}

func (c Config) Ready() bool { return c.AppID != "" && c.AppSecret != "" }

func envOr(k, fb string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fb
}

type Sandbox struct{}

func (Sandbox) CreateMedia(ctx context.Context, auth Auth, caption, imageURL string) (Container, error) {
	_ = ctx
	_ = auth
	_ = imageURL
	if caption == "" {
		caption = "post"
	}
	sum := sha1.Sum([]byte(caption))
	return Container{ID: fmt.Sprintf("creation_%x", sum[:6])}, nil
}

func (Sandbox) PublishMedia(ctx context.Context, auth Auth, creationID string) (PublishedMedia, error) {
	_ = ctx
	_ = auth
	id := "17920238422030506"
	if creationID != "" {
		id = "ig_" + creationID
	}
	return PublishedMedia{
		ID:        id,
		Permalink: "https://www.instagram.com/p/" + id + "/",
		Caption:   "sandbox",
	}, nil
}

type Official struct {
	Config Config
	HTTP   *http.Client
}

func NewOfficial(cfg Config) Official {
	return Official{Config: cfg, HTTP: &http.Client{Timeout: 20 * time.Second}}
}

func (o Official) CreateMedia(ctx context.Context, auth Auth, caption, imageURL string) (Container, error) {
	q := url.Values{}
	q.Set("caption", caption)
	q.Set("image_url", imageURL)
	q.Set("access_token", auth.AccessToken)
	var c Container
	if err := o.post(ctx, "/"+auth.IGUserID+"/media", q, &c); err != nil {
		return Container{}, err
	}
	return c, nil
}

func (o Official) PublishMedia(ctx context.Context, auth Auth, creationID string) (PublishedMedia, error) {
	q := url.Values{}
	q.Set("creation_id", creationID)
	q.Set("access_token", auth.AccessToken)
	var pub PublishedMedia
	if err := o.post(ctx, "/"+auth.IGUserID+"/media_publish", q, &pub); err != nil {
		return PublishedMedia{}, err
	}
	if pub.Permalink == "" && pub.ID != "" {
		pub.Permalink = "https://www.instagram.com/p/" + pub.ID + "/"
	}
	return pub, nil
}

func (o Official) post(ctx context.Context, path string, q url.Values, dest any) error {
	if o.HTTP == nil {
		return fmt.Errorf("instagram client is nil")
	}
	u := o.Config.GraphBase + path
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader([]byte(q.Encode())))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := o.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("instagram %s: %w", path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		return fmt.Errorf("instagram %s: %s %s", path, resp.Status, truncate(raw, 200))
	}
	if err := json.Unmarshal(raw, dest); err != nil {
		return fmt.Errorf("instagram json %s: %w", path, err)
	}
	return nil
}

func truncate(b []byte, n int) string {
	if len(b) <= n {
		return string(b)
	}
	return string(b[:n]) + "…"
}

type Router struct {
	Official API
	Sandbox  API
}

func (r Router) CreateMedia(ctx context.Context, auth Auth, caption, imageURL string) (Container, error) {
	return r.pick(auth).CreateMedia(ctx, auth, caption, imageURL)
}

func (r Router) PublishMedia(ctx context.Context, auth Auth, creationID string) (PublishedMedia, error) {
	return r.pick(auth).PublishMedia(ctx, auth, creationID)
}

func (r Router) pick(auth Auth) API {
	if auth.Connected && auth.AccessToken != "" && r.Official != nil {
		return r.Official
	}
	if r.Sandbox != nil {
		return r.Sandbox
	}
	return Sandbox{}
}
