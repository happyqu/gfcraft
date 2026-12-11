include ./hack/hack-cli.mk

# Update GoFrame and its CLI to latest stable version.
.PHONY: up
up: cli.install
	@$(GF) up -a

# Build binary using configuration from hack/config.yaml.
.PHONY: build
build: cli.install
	@$(GF) build -ew

# Parse api and generate controller/sdk.
.PHONY: ctrl
ctrl: cli.install
	@$(GF) gen ctrl

# Generate Go files for DAO/DO/Entity.
.PHONY: dao
dao: cli.install
	@$(GF) gen dao

# Parse current project go files and generate enums go file.
.PHONY: enums
enums: cli.install
	@$(GF) gen enums

# Generate Go files for Service.
.PHONY: service
service: cli.install
	@$(GF) gen service


# Build docker image.
.PHONY: image
image: cli.install
	$(eval _TAG  = $(shell git describe --dirty --always --tags --abbrev=8 --match 'v*' | sed 's/-/./2' | sed 's/-/./2'))
ifneq (, $(shell git status --porcelain 2>/dev/null))
	$(eval _TAG  = $(_TAG).dirty)
endif
	$(eval _TAG  = $(if ${TAG},  ${TAG}, $(_TAG)))
	$(eval _PUSH = $(if ${PUSH}, ${PUSH}, ))
	@$(GF) docker ${_PUSH} -tn $(DOCKER_NAME):${_TAG};


# Build docker image and automatically push to docker repo.
.PHONY: image.push
image.push:
	@make image PUSH=-p;


# Deploy image and yaml to current kubectl environment.
.PHONY: deploy
deploy:
	@set -e; \
	case "$(DEPLOY_ENV)" in ""|*[!A-Za-z0-9_-]*) echo "DEPLOY_ENV must be an overlay directory name using letters, digits, underscores or hyphens"; exit 1 ;; esac; \
	umask 077; \
	mkdir -p $(ROOT_DIR)/temp/kustomize;\
	cd $(ROOT_DIR)/manifest/deploy/kustomize/overlays/$(DEPLOY_ENV);\
	touch "$(ROOT_DIR)/temp/kustomize.yaml";\
	chmod 600 "$(ROOT_DIR)/temp/kustomize.yaml";\
	kubectl kustomize --load-restrictor=LoadRestrictionsNone . > $(ROOT_DIR)/temp/kustomize.yaml;\
	kubectl   apply -f $(ROOT_DIR)/temp/kustomize.yaml; \
	if [ $(DEPLOY_NAME) != "" ]; then \
		kubectl   patch -n $(NAMESPACE) deployment/$(DEPLOY_NAME) -p "{\"spec\":{\"template\":{\"metadata\":{\"labels\":{\"date\":\"$(shell date +%s)\"}}}}}"; \
	fi;


# Parsing protobuf files and generating go files.
.PHONY: pb
pb: cli.install
	@$(GF) gen pb

# Generate protobuf files for database tables.
.PHONY: pbentity
pbentity: cli.install
	@$(GF) gen pbentity
