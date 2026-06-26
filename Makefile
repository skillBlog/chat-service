.PHONY: generate build run

PROTOC ?= tools/protoc/bin/protoc$(if $(filter Windows_NT,$(OS)),.exe,)
PROTO_INCLUDE ?= tools/protoc/include
PROTO_GEN_GO ?= $(shell go env GOPATH)/bin/protoc-gen-go$(if $(filter Windows_NT,$(OS)),.exe,)
PROTO_GEN_GO_GRPC ?= $(shell go env GOPATH)/bin/protoc-gen-go-grpc$(if $(filter Windows_NT,$(OS)),.exe,)

generate:
	$(PROTOC) -I api/proto -I $(PROTO_INCLUDE) \
		--plugin=protoc-gen-go=$(PROTO_GEN_GO) \
		--plugin=protoc-gen-go-grpc=$(PROTO_GEN_GO_GRPC) \
		--go_out=gen --go_opt=paths=source_relative \
		--go-grpc_out=gen --go-grpc_opt=paths=source_relative \
		api/proto/user/v1/user.proto \
		api/proto/chat/v1/chat.proto

build:
	go build -o bin/server ./cmd/server

run: build
	./bin/server
