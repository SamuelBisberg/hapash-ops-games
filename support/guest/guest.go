// Package guest recognises a Player who has no Account.
package guest

import (
	"crypto/rand"

	"go.laravel.com/web"
)

const sessionKey = "guest_key"

// Key is the random key that this browser's session is recognised by.
func Key(r *web.Request) string {
	if key, ok := r.Session().Value[string](sessionKey); ok {
		return key
	}

	key := rand.Text()
	r.Session().Put(sessionKey, key)

	return key
}
