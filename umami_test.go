package umami_test

import (
	"html/template"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"

	umami "github.com/jeffersongoncalves/laravel-go-umami"
)

func equal(t *testing.T, got template.HTML, want string) {
	t.Helper()
	if string(got) != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}

func TestRendersTheScriptWithItsOptions(t *testing.T) {
	s := umami.Settings{}.Defaults()
	s.WebsiteID = new("abc-123")
	s.HostURL = new("https://events.example.com")
	s.Tag = new("blog")
	s.ExcludeHash = true
	equal(t, umami.Script(s, "n"), `<script nonce="n" async defer data-website-id="abc-123" src="https://cloud.umami.is/script.js" data-host-url="https://events.example.com" data-tag="blog" data-auto-track="true" data-exclude-search="false" data-exclude-hash="true"></script>`)
}

func TestRendersNothingWithoutAWebsiteID(t *testing.T) {
	equal(t, umami.Script(umami.Settings{}.Defaults(), ""), "")
}

func TestRenderReadsTheStoredSettingsAndTheNonce(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{settings.New()},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
	ctx := vite.WithCSPNonce(client.Context(), "n")

	html, err := umami.Render(ctx)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, html, "")

	configured := umami.Settings{WebsiteID: new("abc-123"), HostAnalytics: "https://cloud.umami.is", AutoTrack: true}
	if err := settings.Save(ctx, configured); err != nil {
		t.Fatal(err)
	}
	html, err = umami.Render(ctx)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, html, string(umami.Script(configured, "n")))
	if html == "" {
		t.Fatal("nothing rendered")
	}
}
