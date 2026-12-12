package middleware

import "net/http"

func FlowControlIf(f *FlowController) func(http.Handler) http.Handler {
	if f == nil {
		return func(next http.Handler) http.Handler { return next }
	}
	return f.Middleware()
}
