VERSION ?= dev
BINARY := goedlink

.PHONY: build

build:
	go build -ldflags "-X main.versionNumber=$(VERSION)" -o $(BINARY) .
