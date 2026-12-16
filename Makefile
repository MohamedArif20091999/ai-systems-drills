.PHONY: test race

test:
	go test -v ./...

race:
	go test -race -v ./...
