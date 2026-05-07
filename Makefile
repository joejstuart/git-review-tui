.PHONY: build run test clean install

build:
	go build -o bin/git-review-tui .

run:
	go run .

test:
	go test ./...

clean:
	rm -rf bin/

install:
	go install .
