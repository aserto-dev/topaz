SHELL              := $(shell which bash)

NO_COLOR           := \033[0m
OK_COLOR           := \033[32;01m
ERR_COLOR          := \033[31;01m
WARN_COLOR         := \033[36;01m
ATTN_COLOR         := \033[33;01m

REGISTRY           := ghcr.io
ORG                := aserto-dev
REPO               := topaz
DESCRIPTION        := "Topaz Authorization Service"
LICENSE            := Apache-2.0
WINGET_PKG_ID      := Aserto.Topaz

GOOS               := $(shell go env GOOS)
GOARCH             := $(shell go env GOARCH)
TOPAZ_DIST         := ${PWD}/$(shell cat dist/artifacts.json | jq -r '.[] | select(.name == "topaz").path')
GOPRIVATE          := "github.com/aserto-dev"
DOCKER_BUILDKIT    := 1

EXT_DIR            := ${PWD}/.ext
EXT_BIN_DIR        := ${EXT_DIR}/bin
EXT_TMP_DIR        := ${EXT_DIR}/tmp

TMP_DIR            := ${PWD}/.tmp
TMP_BUF_DIR        := ${TMP_DIR}/buf
TMP_OAI_DIR        := ${TMP_DIR}/openapi

GO_VER             := 1.27
SVU_VER            := 3.4.4
GOTESTSUM_VER      := 1.13.0
GOLANGCI-LINT_VER  := 2.15.0
GORELEASER_VER     := 2.20.0
SYFT_VER           := 1.13.0
BUF_VER            := 1.75.0
MERGE-JSON_VER     := 0.2.1
GOFUMPT_VER        := latest

RELEASE_TAG        := $$(${EXT_BIN_DIR}/svu current)
NEXT_TAG           := $$(${EXT_BIN_DIR}/svu patch)

.DEFAULT_GOAL      := build

export TESTCONTAINERS_RYUK_DISABLED=$(shell docker context inspect --format '{{.Endpoints.docker.Host}}' 2>/dev/null | grep -q ".colima" && echo "true" || echo "false")

.PHONY: deps
deps: clean-deps info install-svu install-goreleaser install-golangci-lint install-gotestsum install-syft install-air install-templ install-gofumpt install-buf install-merge-json
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"

clean-deps:
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@rm -rf ${EXT_DIR}

.PHONY: gover
gover:
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@(go env GOVERSION | grep "go${GO_VER}") || (echo "go version check failed expected go${GO_VER} got $$(go env GOVERSION)"; exit 1)

PHONY: go-fmt
go-fmt: 
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@${EXT_BIN_DIR}/gofumpt -l -w .

.PHONY: build
build: gover
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@${EXT_BIN_DIR}/goreleaser build --config .goreleaser.yml --clean --snapshot --single-target

.PHONY: docker-build
docker-build:
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@docker buildx build \
  --platform=linux/arm64,linux/amd64 \
  --tag ${REGISTRY}/${ORG}/${REPO}:$$(svu current) \
	--tag ${REGISTRY}/${ORG}/${REPO}:latest  \
	--progress=plain \
  --build-arg BUILD_DATE=$$(date -u +"%Y-%m-%dT%H:%M:%SZ") \
	--build-arg TITLE=${REPO} \
  --build-arg VCS_REF=$$(git rev-parse HEAD) \
  --build-arg VERSION=$$(svu current) \
  --build-arg REPO_URL="https://github.com/${ORG}/${REPO}" \
  --build-arg DESCRIPTION=${DESCRIPTION} \
  --build-arg LICENSE=${LICENSE} \
  --push .

.PHONY: docker-build-test
docker-build-test:
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@docker buildx build \
  --platform=linux/${GOARCH} \
  --tag ${REGISTRY}/${ORG}/${REPO}:0.0.0-test-$$(git rev-parse --short HEAD)-$(GOARCH) \
	--progress=plain \
  --build-arg BUILD_DATE=$$(date -u +"%Y-%m-%dT%H:%M:%SZ") \
	--build-arg TITLE=${REPO} \
  --build-arg VCS_REF=$$(git rev-parse HEAD) \
  --build-arg VERSION=$$(svu current) \
  --build-arg REPO_URL="https://github.com/${ORG}/${REPO}" \
  --build-arg DESCRIPTION=${DESCRIPTION} \
  --build-arg LICENSE=${LICENSE} \
  .

PHONY: go-mod-tidy
go-mod-tidy: go-fmt go-work-sync
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@exit_code=0; \
	modules=$$(go work edit -json | jq -r '.Use[].DiskPath // empty'); \
	for mod in $$modules; do \
		if [ "$$mod" = "." ]; then \
			mod_dir=$$(pwd); \
		else \
			mod_dir=$$(realpath "$$mod" 2>/dev/null || echo "$$mod"); \
		fi; \
		echo -e "$(ATTN_COLOR)==> $@ $$mod_dir$(NO_COLOR)"; \
		(cd "$$mod_dir" && go mod tidy) || exit_code=$$?; \
	done; \
	exit $$exit_code

PHONY: go-work-sync
go-work-sync:
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@go work sync

.PHONY: lint
lint: gover
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@${EXT_BIN_DIR}/golangci-lint config path
	@${EXT_BIN_DIR}/golangci-lint config verify
	@exit_code=0; \
	config=${PWD}/.golangci.yaml; \
	modules=$$(go work edit -json | jq -r '.Use[].DiskPath // empty'); \
	for mod in $$modules; do \
		if [ "$$mod" = "." ]; then \
			mod_dir=$$(pwd); \
		else \
			mod_dir=$$(realpath "$$mod" 2>/dev/null || echo "$$mod"); \
		fi; \
		echo -e "$(ATTN_COLOR)==> $@ $$mod_dir$(NO_COLOR)"; \
		(cd "$$mod_dir" && ${EXT_BIN_DIR}/golangci-lint run --config $$config ./...) || exit_code=$$?; \
	done; \
	exit $$exit_code

.PHONY: lint-clean
lint-clean: gover
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@${EXT_BIN_DIR}/golangci-lint cache clean

.PHONY: test
test: gover test-snapshot
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@exit_code=0; \
	modules=$$(go work edit -json | jq -r '.Use[].DiskPath // empty'); \
	for mod in $$modules; do \
		if [ "$$mod" = "." ]; then \
			mod_dir=$$(pwd); \
		else \
			mod_dir=$$(realpath "$$mod" 2>/dev/null || echo "$$mod"); \
		fi; \
		echo -e "$(ATTN_COLOR)==> $@ $$mod_dir$(NO_COLOR)"; \
		(cd "$$mod_dir" && ${EXT_BIN_DIR}/gotestsum --format short-verbose -- -count=1 -v ./... -coverprofile=cover.out -coverpkg=./... ./...) || exit_code=$$?; \
	done; \
	exit $$exit_code

.PHONY: tt
tt: gover test-snapshot
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@${EXT_BIN_DIR}/gotestsum --format short-verbose -- -count=1 -v ./... -coverprofile=cover.out -coverpkg=./... ./...

.PHONY: release
release: gover
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@${EXT_BIN_DIR}/goreleaser release --config .goreleaser.yml --clean

.PHONY: snapshot
snapshot: gover
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@${EXT_BIN_DIR}/goreleaser release --config .goreleaser.yml --clean --snapshot --skip publish

.PHONY: generate
generate:
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@GOBIN=${EXT_BIN_DIR} go generate ./...
	
.PHONY: test-snapshot
test-snapshot:
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@docker image rm ${REGISTRY}/${ORG}/${REPO}:0.0.0-test-$$(git rev-parse --short HEAD)-$$(uname -m) || true
	@${EXT_BIN_DIR}/goreleaser release --config .goreleaser-test.yml --clean --snapshot --skip archive,homebrew,sbom

.PHONE: container-tag
container-tag:
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@scripts/container-tag.sh > .container-tag.env

.PHONY: write-version
write-version:
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@git describe --tags > ./VERSION.txt

.PHONY: topaz-run-test-snapshot
topaz-run-test-snapshot:
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@echo "topaz run $$(${TOPAZ_DIST} config info | jq '.runtime.active_configuration_file')"
	@${TOPAZ_DIST} run --container-tag=0.0.0-test-$$(git rev-parse --short HEAD)-$$(uname -m)

.PHONY: topaz-start-test-snapshot
topaz-start-test-snapshot:
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@echo "topaz start $$(${TOPAZ_DIST} config info | jq '.runtime.active_configuration_name')"
	@${TOPAZ_DIST} start --container-tag=0.0.0-test-$$(git rev-parse --short HEAD)-$$(uname -m)

.PHONY: topaz-restart-test-snapshot
topaz-restart-test-snapshot:
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@echo "topaz restart $$(${TOPAZ_DIST} config info | jq '.runtime.active_configuration_name')"
	@${TOPAZ_DIST} restart --container-tag=0.0.0-test-$$(git rev-parse --short HEAD)-$$(uname -m)

.PHONY: publish-winget
publish-winget:
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@komac --version
	@komac token add --token=$$(gh auth token)
	@komac update ${WINGET_PKG_ID} --version $$(svu current --tag.prefix="") --urls https://github.com/aserto-dev/topaz/releases/download/$$(svu current)/topaz_windows_amd64.zip

.PHONY: grpcui-ds
grpcui-ds:
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@grpcui -insecure -port=59292 -open-browser :9292 &

.PHONY: grpcui-az
grpcui-az:
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@grpcui -insecure -port=58282 -open-browser :8282 &

.PHONY: info
info:
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@echo "REGISTRY:      ${REGISTRY}"
	@echo "ORG:           ${ORG}"
	@echo "REPO:          ${REPO}"
	@echo "GOOS:          ${GOOS}"
	@echo "GOARCH:        ${GOARCH}"
	@echo "EXT_BIN_DIR:   ${EXT_BIN_DIR}"
	@echo "EXT_TMP_DIR:   ${EXT_TMP_DIR}"
	@echo "EXT_BIN_DIR:   ${EXT_BIN_DIR}"
	@echo "TMP_BUF_DIR:   ${TMP_BUF_DIR}"
	@echo "TMP_OAI_DIR:   ${TMP_OAI_DIR}"
	@echo "TOPAZ_DIST:    ${TOPAZ_DIST}"
	@echo "RELEASE_TAG:   ${RELEASE_TAG}"
	@echo "NEXT_TAG:      ${NEXT_TAG}"
	@echo "COLIMA:        ${TESTCONTAINERS_RYUK_DISABLED}"

.PHONY: install-buf
install-buf: ${EXT_BIN_DIR}
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	GOBIN=${EXT_BIN_DIR} go install github.com/bufbuild/buf/cmd/buf@v${BUF_VER}
	@${EXT_BIN_DIR}/buf --version

.PHONY: install-svu
install-svu: ${EXT_BIN_DIR} ${EXT_TMP_DIR}
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@GOBIN=${EXT_BIN_DIR} go install github.com/caarlos0/svu/v3@v${SVU_VER}
	@${EXT_BIN_DIR}/svu --version

.PHONY: install-gotestsum
install-gotestsum: ${EXT_TMP_DIR} ${EXT_BIN_DIR}
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@gh release download v${GOTESTSUM_VER} --repo https://github.com/gotestyourself/gotestsum --pattern "gotestsum_${GOTESTSUM_VER}_${GOOS}_${GOARCH}.tar.gz" --output "${EXT_TMP_DIR}/gotestsum.tar.gz" --clobber
	@tar -xvf ${EXT_TMP_DIR}/gotestsum.tar.gz --directory ${EXT_BIN_DIR} gotestsum &> /dev/null
	@chmod +x ${EXT_BIN_DIR}/gotestsum
	@${EXT_BIN_DIR}/gotestsum --version

.PHONY: install-golangci-lint
install-golangci-lint: ${EXT_TMP_DIR} ${EXT_BIN_DIR}
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@gh release download v${GOLANGCI-LINT_VER} --repo https://github.com/golangci/golangci-lint --pattern "golangci-lint-${GOLANGCI-LINT_VER}-${GOOS}-${GOARCH}.tar.gz" --output "${EXT_TMP_DIR}/golangci-lint.tar.gz" --clobber
	@tar --strip=1 -xvf ${EXT_TMP_DIR}/golangci-lint.tar.gz --strip-components=1 --directory ${EXT_TMP_DIR} &> /dev/null
	@mv ${EXT_TMP_DIR}/golangci-lint ${EXT_BIN_DIR}/golangci-lint
	@chmod +x ${EXT_BIN_DIR}/golangci-lint
	@${EXT_BIN_DIR}/golangci-lint --version

.PHONY: install-goreleaser
install-goreleaser: ${EXT_TMP_DIR} ${EXT_BIN_DIR}
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@gh release download v${GORELEASER_VER} --repo https://github.com/goreleaser/goreleaser --pattern "goreleaser_$$(uname -s)_$$(uname -m).tar.gz" --output "${EXT_TMP_DIR}/goreleaser.tar.gz" --clobber
	@tar -xvf ${EXT_TMP_DIR}/goreleaser.tar.gz --directory ${EXT_BIN_DIR} goreleaser &> /dev/null
	@chmod +x ${EXT_BIN_DIR}/goreleaser
	@${EXT_BIN_DIR}/goreleaser --version

.PHONY: install-syft
install-syft: ${EXT_TMP_DIR} ${EXT_BIN_DIR}
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@gh release download v${SYFT_VER} --repo https://github.com/anchore/syft --pattern "syft_${SYFT_VER}_${GOOS}_${GOARCH}.tar.gz" --output "${EXT_TMP_DIR}/syft.tar.gz" --clobber
	@tar -xvf ${EXT_TMP_DIR}/syft.tar.gz --directory ${EXT_BIN_DIR} syft &> /dev/null
	@chmod +x ${EXT_BIN_DIR}/syft
	@${EXT_BIN_DIR}/syft --version

.PHONY: install-air
install-air: ${EXT_BIN_DIR} ${EXT_TMP_DIR}
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@GOBIN=${EXT_BIN_DIR} go install github.com/air-verse/air@latest
	@${EXT_BIN_DIR}/air -v

.PHONY: install-templ
install-templ: ${EXT_BIN_DIR} ${EXT_TMP_DIR}
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@GOBIN=${EXT_BIN_DIR} go install github.com/a-h/templ/cmd/templ@latest
	@${EXT_BIN_DIR}/templ --version

.PHONY: install-gofumpt
install-gofumpt: ${EXT_BIN_DIR}
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@GOBIN=${EXT_BIN_DIR} go install mvdan.cc/gofumpt@${GOFUMPT_VER}

.PHONY: install-merge-json
install-merge-json: ${EXT_BIN_DIR}
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@GOBIN=${EXT_BIN_DIR} go install github.com/topaz-io/merge-json@v${MERGE-JSON_VER}

PROTOS := authorizer directory

.PHONY: proto
proto: proto-build merge-json

proto-build: ${TMP_BUF_DIR} ${TMP_OAI_DIR}
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@ROOT=$$PWD; \
	for mod in $(PROTOS); do \
		echo -e "$(ATTN_COLOR)==> $@ $$mod $(NO_COLOR)"; \
		cd $$ROOT/proto/$$mod; \
		echo -e "$(ATTN_COLOR)==> $@ $$mod buf dep update$(NO_COLOR)"; \
		${EXT_BIN_DIR}/buf dep update; \
		echo -e "$(ATTN_COLOR)==> $@ $$mod buf format $(NO_COLOR)"; \
		${EXT_BIN_DIR}/buf format . -w; \
		echo -e "$(ATTN_COLOR)==> $@ $$mod buf lint $(NO_COLOR)"; \
		${EXT_BIN_DIR}/buf lint; \
		echo -e "$(ATTN_COLOR)==> $@ $$mod buf build --output ${TMP_BUF_DIR}/$$mod.openapi.bin$(NO_COLOR)"; \
		${EXT_BIN_DIR}/buf build --output ${TMP_BUF_DIR}/$$mod.openapi.bin; \
		echo -e "$(ATTN_COLOR)==> $@ $$mod buf generate ${TMP_BUF_DIR}/$$mod.openapi.bin$(NO_COLOR)"; \
		${EXT_BIN_DIR}/buf generate ${TMP_BUF_DIR}/$$mod.openapi.bin; \
	done

merge-json:
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@${EXT_BIN_DIR}/merge-json -output ./openapi/authorizer/authorizer.openapi.json \
	${TMP_OAI_DIR}/authorizer/v2/authorizer.openapi.json

	@${EXT_BIN_DIR}/merge-json -output ./openapi/directory/directory.openapi.json \
	${TMP_OAI_DIR}/directory/v3/reader/reader.openapi.json \
	${TMP_OAI_DIR}/directory/v3/writer/writer.openapi.json \
	${TMP_OAI_DIR}/directory/v3/model/model.openapi.json

.PHONY: clean
clean:
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@rm -rf ${TMP_DIR}
	@rm -rf ./dist
	@rm -rf ./dist-test

${EXT_BIN_DIR}:
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@mkdir -p ${EXT_BIN_DIR}

${EXT_TMP_DIR}:
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@mkdir -p ${EXT_TMP_DIR}

${TMP_BUF_DIR}:
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@mkdir -p ${TMP_BUF_DIR}

${TMP_OAI_DIR}:        
	@echo -e "$(ATTN_COLOR)==> $@ $(NO_COLOR)"
	@mkdir -p ${TMP_OAI_DIR}
