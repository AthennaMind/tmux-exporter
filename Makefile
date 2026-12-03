BINARY_NAME=tmux-exporter-local

.PHONY: default
default:
	go build \
	-tags osusergo,netgo \
	-ldflags '-w -extldflags "-static" -X main.version=local-test' \
	-v -o ${BINARY_NAME}

sync-vendor:
	go mod tidy
	go mod vendor

local-run: default
	./${BINARY_NAME} --log.level="debug" \
		--log.format="logfmt" \
		--web.telemetry-path="/metrics" \
		--web.listen-address="127.0.0.1:$(or $(TMUX_EXPORTER_PORT),10064)" \
		$(if $(TMUX_SOCKET_PATH),--tmux.socket-path="${TMUX_SOCKET_PATH}") \
		--web.disable-exporter-metrics \
		$(if $(TMUX_ADDITIONAL_ARGS),"${TMUX_ADDITIONAL_ARGS}")

test:
	go test ./...

clean:
	gofmt -s -w $(shell find . -type f -name '*.go'| grep -v "/vendor/\|/.git/")
	go clean
	rm -f ./${BINARY_NAME}

lint:
	gofmt -s -w $(shell find . -type f -name '*.go'| grep -v "/vendor/\|/.git/")
	golangci-lint run --fix
