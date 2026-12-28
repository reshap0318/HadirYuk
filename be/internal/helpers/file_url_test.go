package helpers

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestFileURLSignature(t *testing.T) {
	const path = "storage/public/avatars/a.png"
	start := time.Date(2026, 12, 28, 8, 30, 0, 0, time.UTC)
	now := start
	nowFunc = func() time.Time { return now }
	defer func() { nowFunc = time.Now }()
	t.Setenv("APP_URL", "http://app.test/be/")
	t.Setenv("QR_SECRET_KEY", "test-secret")

	link := GetFileURL(path)
	if !strings.HasPrefix(link, "http://app.test/be/"+path+"?") {
		t.Fatalf("link: %s", link)
	}
	u, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	expires, signature := u.Query().Get("expires"), u.Query().Get("signature")
	check := func(path, expires, signature string) bool { _, ok := CheckFileURL(path, expires, signature); return ok }

	if !check(path, expires, signature) {
		t.Error("a fresh link must work")
	}
	for name, ok := range map[string]bool{
		"other file":     check("storage/public/avatars/b.png", expires, signature),
		"later expiry":   check(path, expires+"0", signature),
		"bad expiry":     check(path, "x", signature),
		"no signature":   check(path, expires, ""),
		"cut signature":  check(path, expires, signature[:32]),
		"other encoding": check(path, expires, strings.ToUpper(signature)),
	} {
		if ok {
			t.Errorf("%s: accepted", name)
		}
	}

	now = start.Add(3 * time.Hour)
	if GetFileURL(path) != link {
		t.Error("the link must stay the same for a while, for the browser cache")
	}
	now = start.Add(8 * time.Hour)
	if !check(path, expires, signature) {
		t.Error("a link must live for at least 8 hours")
	}
	now = start.Add(12 * time.Hour)
	if check(path, expires, signature) {
		t.Error("a link must be dead after 12 hours")
	}

	now = start
	t.Setenv("QR_SECRET_KEY", "other-secret")
	if check(path, expires, signature) {
		t.Error("signature of another key accepted")
	}
	t.Setenv("QR_SECRET_KEY", "")
	if check(path, expires, signature) || check(path, expires, "") || check(path, expires, signFilePath(path, now.Unix()+60)) {
		t.Error("without a key nothing may be accepted")
	}
	if GetFileURL("") != "" {
		t.Error("no file, no link")
	}
}
