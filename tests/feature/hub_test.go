package feature_test

import (
	"net/http"
	"testing"

	"app/tests"
)

func TestGuestsSeeTheHubAtTheRoot(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Hub")
}

func TestTheHubIsTheHomeRoute(t *testing.T) {
	client := tests.New(t)

	// The root route's URL has no path, which the test client can't request as is...
	client.Get(client.Route("home") + "/").AssertOK().AssertInertia("Hub")
}

func TestPagesReceiveTheBrand(t *testing.T) {
	client := tests.New(t)

	client.Get("/").
		AssertProp("brand", map[string]string{
			"name":           "HapashOps",
			"emphasis":       "Ops",
			"tagline":        "Mission-critical procrastination.",
			"hebrew_tagline": "הפסקה מבצעית. תפוקה מינימלית.",
			"auth_image":     "/images/auth.svg",
		}).
		AssertSee("HapashOps</title>")

	client.Get("/images/auth.svg").AssertOK()
}

func TestUnknownPagesRenderTheErrorPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/missing").AssertNotFound().AssertInertia("Error").AssertProp("error.status", http.StatusNotFound)
}
