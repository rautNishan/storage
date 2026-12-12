test:
	go test -v $$(go list ./... | grep -v '/cmd')

cover:
	./.githooks/check-coverage.sh

hooks:
	git config core.hooksPath .githooks

lint:
	./.githooks/pre-commit
