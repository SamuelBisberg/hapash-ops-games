package models

// Identity is what a Player is recognised by: their Account, or else the key in their
// browser's session. A deleted Account leaves its records with neither.
type Identity struct {
	UserID   *int64
	GuestKey *string
}

// Matches reports whether both are one Player's. An Identity of neither is nobody's.
func (i Identity) Matches(other Identity) bool {
	if i.UserID != nil {
		return other.UserID != nil && *other.UserID == *i.UserID
	}

	return i.GuestKey != nil && other.GuestKey != nil && *other.GuestKey == *i.GuestKey
}

// Column is the column, with its value, that finds a Player's records.
func (i Identity) Column() (string, any) {
	if i.UserID != nil {
		return "user_id", *i.UserID
	}

	return "guest_key", *i.GuestKey
}
