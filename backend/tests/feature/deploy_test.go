package feature_test

// Production wiring: secure cookies and the TLS reverse proxy in front of
// the app (TRUSTED_PROXIES).

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/tests"
)

// Test requests come from 192.0.2.1, which plays the reverse proxy here.
const proxyIP = "192.0.2.1"

func TestSessionCookieIsSecureWhenConfigured(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"SESSION_SECURE_COOKIE": "true"}))

	if c := sessionCookie(t, client.Get("/login").AssertOK().Header); !c.Secure {
		t.Errorf("session cookie = %+v, want Secure", c)
	}
}

func TestSessionCookieIsNotSecureOverPlainHTTPByDefault(t *testing.T) {
	client := tests.New(t)

	if c := sessionCookie(t, client.Get("/login").AssertOK().Header); c.Secure {
		t.Errorf("session cookie = %+v, want not Secure over plain http", c)
	}
}

// Behind a trusted proxy the visitor's scheme comes from X-Forwarded-Proto,
// so the session cookie is Secure even without SESSION_SECURE_COOKIE.
func TestTrustedProxyForwardsHTTPS(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"TRUSTED_PROXIES": proxyIP}))

	res := client.WithHeader("X-Forwarded-Proto", "https").Get("/login").AssertOK()
	if c := sessionCookie(t, res.Header); !c.Secure {
		t.Errorf("session cookie = %+v, want Secure behind https proxy", c)
	}
}

// Absolute redirects (signed-in GET /login → home) keep the visitor's https.
func TestTrustedProxyKeepsHTTPSInAbsoluteRedirects(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"TRUSTED_PROXIES": proxyIP}))
	makeUser(t, client, "admin", "pw123456")
	viaProxy := client.WithHeader("X-Forwarded-Proto", "https")
	signIn(viaProxy, "admin", "pw123456").AssertAuthenticated()

	res := viaProxy.WithoutRedirects().Get("/login").AssertFound()
	if to := res.Header.Get("Location"); !strings.HasPrefix(to, "https://") {
		t.Errorf("Location = %q, want an https URL", to)
	}
}

// The login throttle keys on the visitor's IP: behind a trusted proxy that is
// X-Forwarded-For, so one visitor's failures don't lock out another.
func TestTrustedProxyGivesLoginThrottleTheVisitorIP(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"TRUSTED_PROXIES": proxyIP}))
	user := makeUser(t, client, "admin", "pw123456")

	attacker := client.WithHeader("X-Forwarded-For", "203.0.113.7")
	for range 5 {
		attempt(attacker, "admin", "wrong").AssertInvalidMessage("username", "Incorrect username or password")
	}
	attempt(attacker, "admin", "pw123456").AssertInvalidMessage("username", "Too many sign-in attempts. Try again in a minute.")

	signIn(client.NewBrowser().WithHeader("X-Forwarded-For", "198.51.100.9"), "admin", "pw123456").
		AssertAuthenticatedAs(&user)
}

// Without TRUSTED_PROXIES anyone could forge X-Forwarded-For, so it is
// ignored: every request counts against the caller's own address.
func TestUntrustedForwardedForIsIgnored(t *testing.T) {
	client := tests.New(t)
	makeUser(t, client, "admin", "pw123456")

	for range 5 {
		attempt(client.WithHeader("X-Forwarded-For", "203.0.113.7"), "admin", "wrong").AssertInvalidMessage("username", "Incorrect username or password")
	}
	attempt(client.NewBrowser().WithHeader("X-Forwarded-For", "198.51.100.9"), "admin", "pw123456").
		AssertInvalidMessage("username", "Too many sign-in attempts. Try again in a minute.")
}

// The container healthcheck: distroless has no curl, so the binary probes its
// own /healthz on the loopback address.
func TestHealthCheckCommandProbesHealthz(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"SERVER_PORT": "3000"}))
	probe := httpclienttest.New(client).Respond("http://127.0.0.1:3000/healthz", httpclienttest.JSON(map[string]bool{"ok": true}))

	client.Command("health:check").AssertSuccessful()
	probe.AssertSentCount(1)
}

// Production TrustHosts answers only APP_URL's host, so the probe must send
// it. The fake doesn't record Host, so a real loopback server checks it.
func TestHealthCheckCommandSendsAppURLHost(t *testing.T) {
	var host string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host = r.Host
		w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(server.Close)
	_, port, err := net.SplitHostPort(strings.TrimPrefix(server.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	client := tests.New(t, laraveltest.Env(map[string]string{
		"SERVER_PORT": port,
		"APP_URL":     "https://wangku.example.com",
	}))

	client.Command("health:check").AssertSuccessful()
	if host != "wangku.example.com" {
		t.Errorf("Host = %q, want APP_URL's host wangku.example.com", host)
	}
}

func TestHealthCheckCommandFailsWhenUnhealthy(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).
		Respond("*/healthz", httpclienttest.Status(http.StatusServiceUnavailable))

	client.Command("health:check").AssertFailed()
}

func TestHealthCheckCommandFailsWhenServerIsDown(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond("*/healthz", httpclienttest.FailedConnection())

	client.Command("health:check").AssertFailed()
}
