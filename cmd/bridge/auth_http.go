package main

import "net/http"

type authenticatedHandler func(
	w http.ResponseWriter,
	r *http.Request,
	principal Principal,
)

func (a TokenAuthenticator) RequireAuth(
	next authenticatedHandler,
) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			principal, err := a.Authenticate(r)

			if err != nil {
				w.Header().Set("WWW-Authenticate", "Bearer")
				writeAPIError(w, http.StatusUnauthorized, apiError{Code: "unauthorized"})
				return
			}

			next(w, r, principal)
		},
	)
}
