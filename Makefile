.PHONY: all
all: build run

IMAGE ?= ghcr.io/mbana/go-speedtest-cli
TAG ?= latest

# Determine if we should use: podman or docker as the container engine. If podman is available, use it. Otherwise, use docker.
CONTAINER_ENGINE = $(shell podman version >/dev/null 2>&1 && which podman)
ifeq ($(CONTAINER_ENGINE),)
	CONTAINER_ENGINE ?= $(shell docker version >/dev/null 2>&1 && which docker)
endif

.PHONY: build
build:
	$(CONTAINER_ENGINE) build --file Dockerfile --tag '$(IMAGE):$(TAG)' .

.PHONY: push
push:
	$(CONTAINER_ENGINE) push '$(IMAGE):$(TAG)'

.PHONY: run
run:
	$(CONTAINER_ENGINE) run --rm -it '$(IMAGE):$(TAG)'
