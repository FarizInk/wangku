package feature_test

import (
	"net/http"
	"testing"

	"app/tests"
	"app/version"
)

func TestAPIVersionTellsTheAppWhatThisServerIs(t *testing.T) {
	client := tests.New(t)

	// even an app far too old for the gate learns why
	res := client.WithHeader(version.Header, "0.1.0").Get("/api/version").AssertOK()
	got := res.JSON[map[string]string]()
	want := map[string]string{
		"version":     "dev",
		"min_android": version.MinAndroid,
		"apk_url":     "https://github.com/FarizInk/wangku/releases/latest/download/wangku.apk",
	}
	for key, value := range want {
		if got[key] != value {
			t.Errorf("%s = %q, want %q", key, got[key], value)
		}
	}
	if len(got) != len(want) {
		t.Errorf("body = %v, want only %v", got, want)
	}
}

func TestAppOlderThanMinAndroidGets426(t *testing.T) {
	client := tests.New(t)
	makeUser(t, client, "sari", "pw123456")
	body := map[string]string{"username": "sari", "password": "pw123456"}

	for _, sent := range []string{"1.0.9", "0.9.0", "garbage", "1.1"} {
		res := client.WithHeader(version.Header, sent).PostJSON("/api/auth/login", body)
		res.AssertStatus(http.StatusUpgradeRequired)
		got := res.JSON[map[string]string]()
		if got["error"] != "update_required" || got["min_android"] != version.MinAndroid {
			t.Errorf("%s: body = %v", sent, got)
		}
	}
	// a guarded route answers 426 before it asks for a token
	client.WithHeader(version.Header, "1.0.0").Get("/api/dompet").AssertStatus(http.StatusUpgradeRequired)

	for _, sent := range []string{version.MinAndroid, "1.1.0-dev", "9.0.0"} {
		client.WithHeader(version.Header, sent).PostJSON("/api/auth/login", body).AssertOK()
	}
	// apps before 1.1.0 send no header at all, and keep working
	client.PostJSON("/api/auth/login", body).AssertOK()
}

func TestAPKDownloadFollowsTheServersVersion(t *testing.T) {
	defer func(v string) { version.Current = v }(version.Current)
	version.Current = "1.2.0"

	res := tests.New(t).WithoutRedirects().Get("/unduh/apk").AssertFound()
	if got := res.Header.Get("Location"); got != "https://github.com/FarizInk/wangku/releases/download/android-v1.2.0/wangku.apk" {
		t.Errorf("Location = %q", got)
	}
}
