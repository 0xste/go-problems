# go-problems
GO implementation of RFC-7807 compliant library for defining HTTP errors.

```sh
go get github.com/0xste/go-problems
```

```go
factory := problems.NewProblemFactory("trace-id")
handler := factory.ErrorHandlerMiddleware(mux) // panics become a 500 application/problem+json
```

Behaviour is specified in [spec/features/](spec/features).
Test with `go test -race ./... && go -C spec test -race ./...`.
