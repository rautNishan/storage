# make test    shows only the failing tests and their errors
# make test-v  shows every test and its logs
# Narrow either one down:  make test-v PKG=./internal/tuple RUN=TestEncodeRow_Layout
PKG ?= $$(go list ./... | grep -v '/cmd')
RUN ?= .

test:
	@go test -count=1 -run '$(RUN)' $(PKG)

test-v:
	@go test -v -count=1 -run '$(RUN)' $(PKG)

cover:
	./.githooks/check-coverage.sh

hooks:
	git config core.hooksPath .githooks

lint:
	./.githooks/pre-commit
