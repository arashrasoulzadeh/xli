BINARY := xli

.PHONY: build setcap run test install-hooks

build:
	go build -buildvcs=false -o $(BINARY) .

setcap: build
	sudo setcap cap_net_raw+ep ./$(BINARY)

run: setcap
	./$(BINARY) $(filter-out $@,$(MAKECMDGOALS))

test:
	go build ./... && go vet ./... && go test ./...

# Enables .githooks/pre-commit, which fails a commit if a command exists
# that README.md doesn't mention (see "Keeping the docs in sync" in
# README.md).
install-hooks:
	git config core.hooksPath .githooks

%:
	@:
