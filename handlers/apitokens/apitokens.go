// Package apitokens authenticates API requests by the Authorization: Bearer
// token from "Mi cuenta".
package apitokens

import (
	"crypto/sha256"
	"encoding/hex"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Hash is all that is stored, so a leaked database doesn't leak working tokens.
func Hash(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}

func User(r *web.Request) (*models.User, error) {
	token := r.BearerToken()
	if token == "" {
		return nil, nil
	}

	user, err := model.Query[models.User]().WhereEq("api_token", Hash(token)).First(r)

	return auth.Found(&user, err)
}
