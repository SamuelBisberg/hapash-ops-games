// Package brand is the one place the application's branding is set.
package brand

type Brand struct {
	Name string `json:"name"`
	// Emphasis is the ending of Name that the wordmark emphasises.
	Emphasis      string `json:"emphasis"`
	Tagline       string `json:"tagline"`
	HebrewTagline string `json:"hebrew_tagline"`
	// AuthImage is the path, under public/, of the picture on the auth pages.
	AuthImage string `json:"auth_image"`
}

var App = Brand{
	Name:          "HapashOps",
	Emphasis:      "Ops",
	Tagline:       "Mission-critical procrastination.",
	HebrewTagline: "הפסקה מבצעית. תפוקה מינימלית.",
	AuthImage:     "/images/auth.svg",
}
