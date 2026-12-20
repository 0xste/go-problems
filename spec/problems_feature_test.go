// Package spec_test runs the RFC 7807 scenarios. It is a separate module so the library needs no dependencies.
package spec_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/0xste/go-problems"
	"github.com/cucumber/godog"
)

type scenario struct {
	problem *problems.HTTPProblem
	handler http.Handler
	status  int
	header  http.Header
	body    string
}

func (s *scenario) aProblem(problemType, title string, status int, detail string) {
	s.problem = problems.NewProblemFactory("trace-id").NewHTTPProblem(problemType, title, status, detail)
}

func (s *scenario) anExtension(key, value string) error {
	return s.problem.WithExtension(key, value)
}

func (s *scenario) extensionRefused(key string) error {
	var reserved *problems.ErrReservedField
	if err := s.problem.WithExtension(key, "x"); !errors.As(err, &reserved) {
		return fmt.Errorf("WithExtension(%q) = %w, want ErrReservedField", key, err)
	}
	return nil
}

func (s *scenario) aPanickingHandler(message string) {
	panics := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic(message) })
	s.handler = problems.NewProblemFactory("trace-id").ErrorHandlerMiddleware(panics)
}

func (s *scenario) sent() error {
	resp, err := s.problem.ToHTTPResponse()
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }() // reading is what can fail
	body, err := io.ReadAll(resp.Body)
	s.status, s.header, s.body = resp.StatusCode, resp.Header, string(body)
	return err
}

func (s *scenario) requested(path string) {
	recorder := httptest.NewRecorder()
	s.handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
	s.status, s.header, s.body = recorder.Code, recorder.Header(), recorder.Body.String()
}

func (s *scenario) statusIs(want int) error {
	if s.status != want {
		return fmt.Errorf("status = %d, want %d", s.status, want)
	}
	return nil
}

func (s *scenario) contentTypeIs(want string) error {
	if got := s.header.Get("Content-Type"); got != want {
		return fmt.Errorf("Content-Type = %q, want %q", got, want)
	}
	return nil
}

func (s *scenario) memberIs(name, want string) error {
	var members map[string]any
	if err := json.Unmarshal([]byte(s.body), &members); err != nil {
		return fmt.Errorf("body %q: %w", s.body, err)
	}
	if got := members[name]; got != want {
		return fmt.Errorf("member %q = %v, want %q", name, got, want)
	}
	return nil
}

func (s *scenario) doesNotMention(secret string) error {
	if strings.Contains(s.body, secret) {
		return fmt.Errorf("body %q mentions %q", s.body, secret)
	}
	return nil
}

func TestFeatures(t *testing.T) {
	suite := godog.TestSuite{
		ScenarioInitializer: func(sc *godog.ScenarioContext) {
			s := &scenario{}
			sc.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
				*s = scenario{}
				return ctx, nil
			})
			sc.Given(`^a problem of type "([^"]*)" with title "([^"]*)", status (\d+) and detail "([^"]*)"$`, s.aProblem)
			sc.Given(`^it has the extension "([^"]*)" set to "([^"]*)"$`, s.anExtension)
			sc.Given(`^a handler that panics with "([^"]*)"$`, s.aPanickingHandler)
			sc.When(`^it is sent as a response$`, s.sent)
			sc.When(`^a client requests "([^"]*)"$`, s.requested)
			sc.Then(`^adding the extension "([^"]*)" is refused$`, s.extensionRefused)
			sc.Then(`^the response status is (\d+)$`, s.statusIs)
			sc.Then(`^the response is "([^"]*)"$`, s.contentTypeIs)
			sc.Then(`^the member "([^"]*)" is "([^"]*)"$`, s.memberIs)
			sc.Then(`^the response does not mention "([^"]*)"$`, s.doesNotMention)
		},
		Options: &godog.Options{Format: "pretty", Paths: []string{"features"}, Strict: true, TestingT: t},
	}
	if suite.Run() != 0 {
		t.Fatal("feature tests failed")
	}
}
