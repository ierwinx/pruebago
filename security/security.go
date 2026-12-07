// Package security adds the response headers the framework's own
// SecurityHeaders leaves out.
package security

import (
	"crypto/rand"

	"go.laravel.com/vite"
	"go.laravel.com/web"
)

// Headers lets each page run only the scripts that carry the request's nonce,
// and adds the other hardening headers. A header the handler already set wins.
type Headers struct{}

func (Headers) Handle(r *web.Request, next web.Next) *web.Response {
	nonce := rand.Text()
	secure := r.IsSecure()

	res := next(r.WithContext(vite.WithCSPNonce(r.Context(), nonce)))

	set := func(key, value string) {
		if res.Header.Get(key) == "" {
			res.Header.Set(key, value)
		}
	}
	set("Content-Security-Policy", "script-src 'nonce-"+nonce+"' 'strict-dynamic'; object-src 'none'; base-uri 'none'; frame-ancestors 'self'; form-action 'self'")
	set("Referrer-Policy", "strict-origin-when-cross-origin")
	set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=()")
	set("Cross-Origin-Opener-Policy", "same-origin")
	if secure {
		set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
	}

	return res
}
