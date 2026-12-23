package chirpy

import (
	"time"

	"github.com/google/uuid"
	"github.com/hettiger/chirpy/internal/database"
)

type chirps = []chirp

type chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

func newChirpsFromDB(dbChirps []database.Chirp) chirps {
	cs := make(chirps, len(dbChirps))
	for i, c := range dbChirps {
		cs[i] = newChirpFromDB(c)
	}
	return cs
}

func newChirpFromDB(c database.Chirp) chirp {
	return chirp{
		ID:        c.ID,
		CreatedAt: c.CreatedAt.UTC(),
		UpdatedAt: c.UpdatedAt.UTC(),
		Body:      c.Body,
		UserID:    c.UserID,
	}
}

type user struct {
	ID          uuid.UUID `json:"id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Email       string    `json:"email"`
	IsChirpyRed bool      `json:"is_chirpy_red"`
}

func newUserFromDB(u database.User) user {
	return user{
		ID:          u.ID,
		CreatedAt:   u.CreatedAt.UTC(),
		UpdatedAt:   u.UpdatedAt.UTC(),
		Email:       u.Email,
		IsChirpyRed: u.IsChirpyRed,
	}
}

type accessToken struct {
	Token string `json:"token"`
}

type refreshToken struct {
	RefreshToken string `json:"refresh_token"`
}

type tokenPair struct {
	accessToken
	refreshToken
}

type login struct {
	user
	tokenPair
}

func newLoginFromDB(u database.User, token string, refreshToken database.RefreshToken) login {
	return login{
		user:         newUserFromDB(u),
		Token:        token,
		RefreshToken: refreshToken.Token,
	}
}
