ROOT_DIR    = $(shell pwd)
NAMESPACE   = "default"
DEPLOY_NAME = "goframe-template-single"
DOCKER_NAME = "goframe-template-single"

include ./hack/hack-cli.mk
include ./hack/hack.mk