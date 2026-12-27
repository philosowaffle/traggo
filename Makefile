TAGS=netgo osusergo sqlite_omit_load_extension ui
RELEASE_NOTES ?=
VERSION=$(shell git describe --tags --abbrev=0 | cut -c 2-)
COMMIT=$(shell git rev-parse --verify HEAD)
DATE=$(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LD_FLAGS=-s -w -linkmode external -extldflags "-static" -X main.BuildDate=$(DATE) -X main.BuildMode=prod -X main.BuildCommit=$(COMMIT) -X main.BuildVersion=$(VERSION)
BUILD_DIR=./build
PWD=$(shell pwd)
GO_FILES=$(shell find . -type f -name '*.go' -not -path "./vendor/*" -not -path "./generated/*" -not -path "./ui/node_modules/*")

license-dir:
	mkdir -p build/license || true

download-tools:
	go mod download

generate-go:
	go tool gqlgen --verbose

generate-js:
	(cd ui && yarn generate)

generate: generate-go generate-js

verify-generated: generate-go
	@if [ -n "$$(git status --porcelain -- generated)" ]; then \
	  echo "generated/ is out of date; run 'make generate-go' and commit the result"; git status --porcelain -- generated; exit 1; fi

lint-go:
	go vet ./...
	@files="$$(go tool goimports -l $(GO_FILES))"; \
	if [ -n "$$files" ]; then echo "goimports: these files need formatting (run 'make format-go'):"; echo "$$files"; exit 1; fi

lint-js:
	(cd ui && yarn format:check)
	(cd ui && yarn lint:check)

lint: lint-go lint-js

format-go:
	go tool goimports -w $(GO_FILES)

format-js:
	(cd ui && yarn format)

format: format-go format-js

test-go:
	go test --race -coverprofile=coverage.txt -covermode=atomic ./...

test-js:
	(cd ui && CI=true yarn test)

test: test-go test-js

install-go:
	go mod download

install-js:
	(cd ui && yarn)

build-js:
	(cd ui && yarn build)

build-go:
	mkdir -p ${BUILD_DIR}
	CGO_ENABLED=1 go build -a -ldflags '${LD_FLAGS}' -tags '${TAGS}' -o ${BUILD_DIR}/traggo-server

build: build-js
	$(MAKE) build-go

build-bin-local: build

setup: download-tools install generate-js

ci:
	$(MAKE) setup
	$(MAKE) verify-generated
	$(MAKE) lint
	$(MAKE) test
	$(MAKE) build

release:
	docker build -t traggo:build -f docker/Dockerfile.build docker
	docker run \
		--rm \
		-v "$$HOME/.docker/config.json:/root/.docker/config.json" \
		$(if $(RELEASE_NOTES),-v "$(RELEASE_NOTES):/release-notes.md:ro") \
		-e CGO_ENABLED=1 \
		-e GITHUB_TOKEN="$$GITHUB_TOKEN" \
		-v /var/run/docker.sock:/var/run/docker.sock \
		-v $$PWD:/work \
		-w /work \
		traggo:build \
		release --skip=validate --clean $(if $(RELEASE_NOTES),--release-notes=/release-notes.md)

release-snapshot:
	docker build -t traggo:build -f docker/Dockerfile.build docker
	docker run \
		--rm \
		-e CGO_ENABLED=1 \
		-e GITHUB_TOKEN="$$GITHUB_TOKEN" \
		-v /var/run/docker.sock:/var/run/docker.sock \
		-v $$PWD:/work \
		-w /work \
		traggo:build \
		release --clean --snapshot

release-preflight:
	docker build -t traggo:build -f docker/Dockerfile.build docker
	docker run --rm -e CGO_ENABLED=1 -v $$PWD:/work -w /work traggo:build \
		build --snapshot --clean
	@count=0; \
	for b in dist/*/traggo dist/*/traggo.exe; do \
		[ -e "$$b" ] || continue; \
		count=$$((count + 1)); \
		tags=$$(go version -m "$$b" | awk '$$1 == "build" { for (i = 2; i <= NF; i++) if ($$i ~ /^-tags=/) { sub(/^-tags=/, "", $$i); print $$i; exit } }'); \
		case ",$$tags," in \
			*,ui,*) ;; \
			*) echo "::error::$$b built without the ui tag (tags='$$tags')"; exit 1 ;; \
		esac; \
	done; \
	if [ "$$count" -ne 4 ]; then \
		echo "::error::expected 4 GoReleaser binaries, found $$count"; exit 1; \
	fi
	bash .github/scripts/ui-smoke.sh dist/linux-amd64_linux_amd64_v1/traggo

install: install-go install-js

.PHONY: license-dir download-tools generate-go generate-js generate verify-generated \
	lint-go lint-js lint format-go format-js format test-go test-js test \
	install-go install-js install build-js build-go build build-bin-local setup ci \
	release release-snapshot release-preflight
