package problems

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"slices"
)

// ProblemFactory creates problems that share a trace key.
type ProblemFactory struct {
	TraceKey *string
}

// NewProblemFactory returns a ProblemFactory using traceKey.
func NewProblemFactory(traceKey string) *ProblemFactory {
	return &ProblemFactory{TraceKey: &traceKey}
}

// HTTPProblem is a problem detail object.
type HTTPProblem struct {
	Type     string
	Title    string
	Detail   string
	Status   int
	Instance string

	extensions map[string]any
	traceKey   *string
}

// NewHTTPProblem returns a problem with the standard members set.
func (pf *ProblemFactory) NewHTTPProblem(problemType, title string, status int, detail string) *HTTPProblem {
	return &HTTPProblem{
		Type:     problemType,
		Title:    title,
		Status:   status,
		Detail:   detail,
		traceKey: pf.TraceKey,
	}
}

// ToHTTPResponse implements the https://www.ietf.org/rfc/rfc7807 spec
func (hp *HTTPProblem) ToHTTPResponse() (*http.Response, error) {
	jsonBytes, err := json.Marshal(hp)
	if err != nil {
		// unlikely
		return nil, err
	}
	resp := &http.Response{
		StatusCode: hp.Status,
		Header: http.Header{
			"Content-Type": []string{"application/problem+json"},
		},
		Body: io.NopCloser(bytes.NewReader(jsonBytes)),
	}
	return resp, nil
}

// WithExtension adds an extension member. Standard member names return ErrReservedField.
func (hp *HTTPProblem) WithExtension(key string, value any) error {
	if isReservedExtensionName(key) {
		return &ErrReservedField{key}
	}
	if hp.extensions == nil {
		hp.extensions = map[string]any{}
	}
	hp.extensions[key] = value
	return nil
}

// WithContext reads the trace value from ctx.
func (hp *HTTPProblem) WithContext(ctx context.Context) {
	traceVal := ctx.Value(hp.traceKey)
	if traceVal != nil {
		s := traceVal.(string)
		hp.traceKey = &s
	}
}

// HttpProblems is a list of problems, sent as a 207 response.
type HttpProblems []HTTPProblem

// NewHttpProblems groups problems.
func (pf *ProblemFactory) NewHttpProblems(problems ...HTTPProblem) HttpProblems {
	return HttpProblems(problems)
}

// ToHTTPResponse implements the https://www.ietf.org/rfc/rfc4918 spec
func (hs *HttpProblems) ToHTTPResponse() (*http.Response, error) {
	jsonBytes, err := json.Marshal(hs)
	if err != nil {
		// unlikely
		return nil, err
	}

	bodyReader := bytes.NewBuffer(jsonBytes)

	resp := &http.Response{
		StatusCode: http.StatusMultiStatus,
		Header: http.Header{
			"Content-Type": []string{"application/problem+json"},
		},
		Body: io.NopCloser(bodyReader),
	}
	return resp, nil
}

// ParseHTTPResponse reads a problem from resp and closes its body. Extensions are not parsed.
func ParseHTTPResponse(resp *http.Response) (*HTTPProblem, error) {
	defer func() { _ = resp.Body.Close() }() // reading is what can fail

	// Read the response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// Parse the response body as an HTTP problem
	var problem HTTPProblem
	err = json.Unmarshal(body, &problem)
	if err != nil {
		return nil, err
	}

	return &problem, nil
}

// ErrReservedField reports an extension that uses a standard member name.
type ErrReservedField struct {
	Field string
}

// Error implements error.
func (e *ErrReservedField) Error() string {
	return fmt.Sprintf("invalid field used in extensions: %s", e.Field)
}

// MarshalJSON writes the standard and extension members as one object.
func (hp *HTTPProblem) MarshalJSON() ([]byte, error) {
	m := map[string]any{
		fieldType:     hp.Type,
		fieldTitle:    hp.Title,
		fieldDetail:   hp.Detail,
		fieldStatus:   hp.Status,
		fieldInstance: hp.Instance,
	}
	for extn := range hp.extensions {
		if isReservedExtensionName(extn) {
			return nil, &ErrReservedField{extn}
		}
	}
	// iterate again so we don't have risk of partial writes
	for k, v := range hp.extensions {
		m[k] = v
	}
	return json.Marshal(m)
}

// Equal reports whether two problems match, ignoring Type.
func (hp *HTTPProblem) Equal(other *HTTPProblem) bool {
	if hp.Title != other.Title {
		return false
	}
	if hp.Detail != other.Detail {
		return false
	}
	if hp.Status != other.Status {
		return false
	}
	if hp.Instance != other.Instance {
		return false
	}
	if !reflect.DeepEqual(hp.extensions, other.extensions) {
		return false
	}
	return true
}

const (
	fieldType     = "type"
	fieldTitle    = "title"
	fieldDetail   = "detail"
	fieldStatus   = "status"
	fieldInstance = "instance"
)

func isReservedExtensionName(field string) bool {
	return slices.Contains([]string{fieldType, fieldTitle, fieldDetail, fieldStatus, fieldInstance}, field)
}
