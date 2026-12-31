package guest

import "go.laravel.com/web"

const avatarKey = "guest_avatar"

// Avatar is the slug of this Guest's Avatar, or nil before they have one.
func Avatar(r *web.Request) *string {
	if slug, ok := r.Session().Value[string](avatarKey); ok {
		return &slug
	}

	return nil
}

func RememberAvatar(r *web.Request, slug string) {
	r.Session().Put(avatarKey, slug)
}
