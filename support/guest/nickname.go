package guest

import "go.laravel.com/web"

const nicknameKey = "guest_nickname"

// Nickname is what this Guest last went by, or empty.
func Nickname(r *web.Request) string {
	nickname, _ := r.Session().Value[string](nicknameKey)

	return nickname
}

func RememberNickname(r *web.Request, nickname string) {
	r.Session().Put(nicknameKey, nickname)
}
