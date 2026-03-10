BINARY=gh-oss

.PHONY: build
build:
	go build -o bin/$(BINARY) ./

.PHONY: install
install:
	go install ./
