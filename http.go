package logger

import "net/http"

// Todo decide how to handle http updates
func verbosityHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		defaultLogger.verbosity=
	}
}