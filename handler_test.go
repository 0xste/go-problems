package problems

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestErrorHandlerMiddleware(t *testing.T) {
	// Set up the test case
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic(errors.New("test error"))
	})
	problemFactory := NewProblemFactory(traceId)

	middleware := problemFactory.ErrorHandlerMiddleware(handler)
	req, err := http.NewRequest("GET", "/test", nil)
	if err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()

	// Call the middleware and check the response
	middleware.ServeHTTP(recorder, req)
	if got, want := recorder.Header().Get("Content-Type"), "application/problem+json"; got != want {
		t.Errorf("Content-Type = %q, want %q", got, want)
	}
	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("Expected status code %d but got %d", http.StatusInternalServerError, recorder.Code)
	}
	expectedProblem := problemFactory.NewHTTPProblem(
		http.StatusText(http.StatusInternalServerError),
		"An internal server error occurred.",
		http.StatusInternalServerError,
		"The request could not be completed.",
	)
	expectedProblem.WithContext(req.Context())
	expectedProblem.Instance = "/test"

	actualProblem, err := ParseHTTPResponse(recorder.Result())
	if err != nil {
		t.Fatal(err)
	}
	if !actualProblem.Equal(expectedProblem) {
		t.Errorf("Expected HTTP problem %+v but got %+v", expectedProblem, actualProblem)
	}
}

func TestWithExtension(t *testing.T) {
	problem := NewProblemFactory("trace").NewHTTPProblem("type", "title", http.StatusBadRequest, "detail")
	if err := problem.WithExtension("balance", 30); err != nil {
		t.Fatalf("WithExtension(balance) = %v, want nil", err)
	}
}
