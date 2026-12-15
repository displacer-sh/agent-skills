.PHONY: build check test vet fmt

# build writes every agent's files from skills/.
build:
	go run ./cmd/skillgen

# check fails if the generated files differ from what build would write.
check:
	go run ./cmd/skillgen -check

test:
	go test -count=1 ./...

vet:
	go vet ./...

fmt:
	gofmt -l -w .
