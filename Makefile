SOURCE_URL := $(shell git config --get remote.origin.url | sed -En \
		-e 's|^git@([^:]+):|https://\1/|' \
		-e 's|^ssh://git@|https://|' \
		-e 's|\.git$$||' \
		-e '\|^https://[a-zA-Z0-9.-]+/[a-zA-Z0-9._/-]+$$|p')

.PHONY: build run

build:
	go build -ldflags "-X venbotgo/internal/command.sourceURL=$(SOURCE_URL)" -o venbotgo .

run: build
	./venbotgo