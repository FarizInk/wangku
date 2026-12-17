package commands

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/httpclient"
)

// HealthCheck is the container healthcheck: the distroless image has no
// shell or curl, so the binary probes its own /healthz over loopback. The
// Host header is APP_URL's, because production TrustHosts rejects others.
type HealthCheck struct{}

func (*HealthCheck) Name() string        { return "health:check" }
func (*HealthCheck) Description() string { return "Exit 0 when this server's /healthz answers 200" }

func (*HealthCheck) Run(ctx context.Context, c *console.Console) error {
	cfg := config.From(ctx)
	host := ""
	if app, err := url.Parse(cfg.App.URL); err == nil {
		host = app.Host
	}

	res, err := httpclient.Timeout(3*time.Second).
		BeforeSending(func(req *http.Request) error {
			if host != "" {
				req.Host = host
			}
			return nil
		}).
		Get(ctx, fmt.Sprintf("http://127.0.0.1:%d/healthz", cfg.Server.Port))
	if err != nil {
		return err
	}
	if res.Status != http.StatusOK {
		return fmt.Errorf("/healthz answered %d", res.Status)
	}

	return nil
}
