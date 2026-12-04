APP      := abyss-echo
VERSION  ?= $(shell tr -d '\r' < VERSION)
LDFLAGS  := -s -w -X main.version=$(VERSION)

.PHONY: build run test vet dist clean

build:
	@mkdir -p bin
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/$(APP) .

run:
	go run .

test:
	go test ./...

vet:
	go vet ./...

dist:
	VERSION=$(VERSION) ./scripts/build-all.sh

clean:
	rm -rf bin dist
