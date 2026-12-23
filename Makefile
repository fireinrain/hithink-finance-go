.PHONY: test race vet build check fmt

test:
	go test ./...

race:
	go test -race ./...

vet:
	go vet ./...

build:
	go build ./...

fmt:
	gofmt -w *.go examples/basic/*.go

check: fmt test race vet build
