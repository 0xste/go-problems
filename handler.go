package problems

import (
	"encoding/json"
	"log"
	"net/http"
)

// ErrorHandlerMiddleware recovers panics from next and replies with a 500 problem document.
// The panic value is logged, never sent to the client.
func (pf *ProblemFactory) ErrorHandlerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		path := r.URL.Path
		defer func() {
			if r := recover(); r != nil {
				log.Printf("problems: recovered panic on %q: %v", path, r)

				// Create a new HTTP Problem with the recovered error
				problem := pf.NewHTTPProblem(
					http.StatusText(http.StatusInternalServerError),
					"An internal server error occurred.",
					http.StatusInternalServerError,
					"The request could not be completed.",
				)
				problem.WithContext(ctx)
				problem.Instance = path

				// Write the HTTP Problem as the response
				w.Header().Set("Content-Type", "application/problem+json")
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(problem) // the client has gone if this fails
			}
		}()
		next.ServeHTTP(w, r)
	})
}
