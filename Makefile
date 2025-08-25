include .env

update:
	go mod tidy

linter:
	golangci-lint run --fast ./...

build:
	mkdir -p ${BUILD_DIR}
	go build -o ${BUILD_DIR}/${BINARY_NAME} ${SRC_DIR}

start:
	${BUILD_DIR}/${BINARY_NAME}

run: update linter build start

LOCAL_BIN := $(CURDIR)/bin
OUT_PATH := $(CURDIR)/pkg

bin-deps: export GOBIN := $(LOCAL_BIN)
bin-deps: export PROTOC_VERSION := protoc-31.1-linux-x86_64
bin-deps:
	curl -LO https://github.com/protocolbuffers/protobuf/releases/download/v31.1/$(PROTOC_VERSION).zip
	unzip -o $(PROTOC_VERSION).zip -d $(LOCAL_BIN)
	rm $(PROTOC_VERSION).zip

	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	go install github.com/envoyproxy/protoc-gen-validate@latest
	go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest
	go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@latest
	go install github.com/pressly/goose/v3/cmd/goose@latest

generate: export GOBIN := $(LOCAL_BIN)
generate:
	mkdir -p $(OUT_PATH)
	$(LOCAL_BIN)/bin/protoc --proto_path=api --proto_path=vendor.protogen \
		--go_out=$(OUT_PATH) --go_opt=paths=source_relative --plugin protoc-gen-go="${GOBIN}/protoc-gen-go" \
		--go-grpc_out=$(OUT_PATH) --go-grpc_opt=paths=source_relative --plugin protoc-gen-go-grpc="${GOBIN}/protoc-gen-go-grpc" \
		--validate_out="lang=go,paths=source_relative:/home/user/Desktop/GitLab/homework/pkg" --plugin protoc-gen-validate=$(LOCAL_BIN)/protoc-gen-validate \
		--grpc-gateway_out=$(OUT_PATH) --grpc-gateway_opt=paths=source_relative --plugin protoc-gen-grpc-gateway=$(LOCAL_BIN)/protoc-gen-grpc-gateway \
		--openapiv2_out=$(OUT_PATH) --plugin=protoc-gen-openapiv2=$(LOCAL_BIN)/protoc-gen-openapiv2 \
		api/pvz/pvz.proto
	go mod tidy
	go mod vendor

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

DATABASE_DSN=postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@$(POSTGRES_HOST):$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=disable
GOOSE := $(LOCAL_BIN)/goose

goose-add:
	$(GOOSE) -dir ./migrations postgres "$(DATABASE_DSN)" create $(NAME) sql

goose-up:
	$(GOOSE) -dir ./migrations postgres "$(DATABASE_DSN)" up

goose-down:
	$(GOOSE) -dir ./migrations postgres "$(DATABASE_DSN)" down

goose-status:
	$(GOOSE) -dir ./migrations postgres "$(DATABASE_DSN)" status

.vendor-proto/validate:
	git clone -b main --single-branch --depth=2 --filter=tree:0 \
	https://github.com/bufbuild/protoc-gen-validate vendor.protogen/tmp && \
	cd vendor.protogen/tmp && \
	git sparse-checkout set --no-cone validate && \
	git checkout
	mkdir -p vendor.protogen/validate
	mv vendor.protogen/tmp/validate vendor.protogen/
	rm -rf vendor.protogen/tmp

.vendor-proto/google/api:
	git clone -b master --single-branch -n --depth=1 --filter=tree:0 \
 		https://github.com/googleapis/googleapis vendor.protogen/googleapis && \
 		cd vendor.protogen/googleapis && \
		git sparse-checkout set --no-cone google/api && \
		git checkout
		mkdir -p vendor.protogen/google
		mv vendor.protogen/googleapis/google/api vendor.protogen/google
		rm -rf vendor.protogen/googleapis

.vendor-proto/protoc-gen-openapiv2/options:
	git clone -b main --single-branch -n --depth=1 --filter=tree:0 \
 		https://github.com/grpc-ecosystem/grpc-gateway vendor.protogen/grpc-ecosystem && \
 		cd vendor.protogen/grpc-ecosystem && \
		git sparse-checkout set --no-cone protoc-gen-openapiv2/options && \
		git checkout
		mkdir -p vendor.protogen/protoc-gen-openapiv2
		mv vendor.protogen/grpc-ecosystem/protoc-gen-openapiv2/options vendor.protogen/protoc-gen-openapiv2
		rm -rf vendor.protogen/grpc-ecosystem

install-minimock: export GOBIN := $(LOCAL_BIN)
install-minimock:
	@if [ ! -f "$(LOCAL_BIN)/minimock" ]; then \
		echo "Installing minimock..."; \
		go install github.com/gojuno/minimock/v3/cmd/minimock@latest; \
	fi

generate-mocks: install-minimock
	@echo "Generating mocks..."
	$(LOCAL_BIN)/minimock -i gitlab.ozon.dev/r_lion_martinov/homework/internal/storage/pvz_store.PVZ -o ./internal/storage/pvz_store/mock -p mock
	$(LOCAL_BIN)/minimock -i gitlab.ozon.dev/r_lion_martinov/homework/internal/service/packaging.Package -o ./internal/service/packaging/mock -p mock
	$(LOCAL_BIN)/minimock -i gitlab.ozon.dev/r_lion_martinov/homework/internal/service/packaging.PackageComboStrategy -o ./internal/service/packaging/mock -p mock
	$(LOCAL_BIN)/minimock -i gitlab.ozon.dev/r_lion_martinov/homework/internal/service.TaskProcessor -o ./internal/service/mock -p mock
	@echo "Mocks generated successfully"

COVERAGE_DIR := coverage_reports

.PHONY: test-coverage-unit test-coverage-repo test-coverage-e2e coverage-dir

coverage-dir:
	@mkdir -p $(COVERAGE_DIR)

test-coverage-unit: coverage-dir
	@echo "Running unit tests with coverage..."
	go test -v -race -coverprofile=$(COVERAGE_DIR)/coverage-unit.out -covermode=atomic ./internal/usecase ./internal/service/packaging
	@echo "Coverage report generated: $(COVERAGE_DIR)/coverage-unit.out"
	go tool cover -html=$(COVERAGE_DIR)/coverage-unit.out -o $(COVERAGE_DIR)/coverage-unit.html
	@echo "HTML coverage report generated: $(COVERAGE_DIR)/coverage-unit.html"

test-coverage-repo: coverage-dir
	@echo "Running repository integration tests (isolated containers)..."
	go test -v -race -coverprofile=$(COVERAGE_DIR)/coverage-repo.out -covermode=atomic ./internal/storage/pvz_store/sql_store
	@echo "Coverage report generated: $(COVERAGE_DIR)/coverage-repo.out"
	go tool cover -html=$(COVERAGE_DIR)/coverage-repo.out -o $(COVERAGE_DIR)/coverage-repo.html
	@echo "HTML coverage report generated: $(COVERAGE_DIR)/coverage-repo.html"

test-coverage-e2e: coverage-dir
	@echo "Running e2e tests with coverage..."
	go test -v -race -coverpkg=./internal/handlers/grpc_handlers -coverprofile=$(COVERAGE_DIR)/coverage-e2e.out -covermode=atomic ./tests
	@echo "Coverage report generated: $(COVERAGE_DIR)/coverage-e2e.out"
	go tool cover -html=$(COVERAGE_DIR)/coverage-e2e.out -o $(COVERAGE_DIR)/coverage-e2e.html
	@echo "HTML coverage report generated: $(COVERAGE_DIR)/coverage-e2e.html"

test-workerpool:
	@echo "Running worker pool tests..."
	go test -v -race ./internal/app
	@echo "Worker pool tests completed"

test-kafka-worker:
	@echo "Running kafka worker tests..."
	go test -v -race ./internal/service
	@echo "Kafka worker tests completed"


