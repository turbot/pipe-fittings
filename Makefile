test:
	go clean -testcache
	go test ./... -timeout 120s

# The checks of the PR test (.github/workflows/test-pr.yml) that need no cloud account: the linter, then the tests.
# It needs golangci-lint on the PATH (https://golangci-lint.run/welcome/install/).
test-pr:
	golangci-lint run --timeout=15m
	$(MAKE) test
