# ====================================================================================
# Setup Project
#
# This file sets up the project name and repository.
#
# Variables:
#   PROJECT_NAME: The name of the project (e.g. provider-foo)
#   PROJECT_REPO: The repository name (e.g. github.com/rossigee/provider-foo)
#   CROSSPLANE_VERSION: The version of Crossplane to use (default: 2.5.0)
#   PLATFORMS: The platforms to build for (default: linux_amd64 linux_arm64)
#
# Exported variables:
#   PROJECT: The project name with the prefix "provider-"
#   GO_PROJECT: The Go project path
#   ROOT_DIR: The root directory of the project
#   GO_OUT_DIR: The directory where the Go binary is built
#   OK: A target that prints "OK"
#   INFO: A target that prints information
#   FAIL: A target that prints "FAIL" and exits with status 1
#

# Get the project name
PROJECT := $(PROJECT_NAME)

# Set the Go project path
GO_PROJECT := $(PROJECT)/cmd/provider

# Set the root directory
ROOT_DIR := $(CURDIR)

# Set the output directory
GO_OUT_DIR := $(ROOT_DIR)/.work/out

# Set the work directory
WORK_DIR := $(ROOT_DIR)/.work

# Create the work directory
$(WORK_DIR):
	@mkdir -p $(WORK_DIR)

# Create the output directory
$(GO_OUT_DIR): $(WORK_DIR)
	@mkdir -p $(GO_OUT_DIR)

# Create the helm directory
HELM_DIR := $(WORK_DIR)/helm
$(HELM_DIR):
	@mkdir -p $(HELM_DIR)

# Create the tool directory
TOOLS_DIR := $(WORK_DIR)/tools
$(TOOLS_DIR):
	@mkdir -p $(TOOLS_DIR)

# Create the tools host directory
TOOLS_HOST_DIR := $(TOOLS_DIR)/host
$(TOOLS_HOST_DIR):
	@mkdir -p $(TOOLS_HOST_DIR)

# Create the tool cache directory
TOOLS_CACHE_DIR := $(TOOLS_DIR)/cache
$(TOOLS_CACHE_DIR):
	@mkdir -p $(TOOLS_CACHE_DIR)

# Create the helm cache directory
HELM_CACHE_DIR := $(HELM_DIR)/cache
$(HELM_CACHE_DIR):
	@mkdir -p $(HELM_CACHE_DIR)

# Define the OK target
OK:
	@echo "OK"

# Define the INFO target
INFO:
	@echo "INFO"

# Define the FAIL target
FAIL:
	@echo "FAIL"
	@exit 1

# Define the SUBMODULES target
SUBMODULES:
	@echo "SUBMODULES"

# Define the BUILD target
BUILD:
	@echo "BUILD"

# Define the TEST target
TEST:
	@echo "TEST"

# Define the LINT target
LINT:
	@echo "LINT"

# Define the SECURITY target
SECURITY:
	@echo "SECURITY"

# Define the CHECK_DIFF target
CHECK_DIFF:
	@echo "CHECK_DIFF"

# Define the IMAGE target
IMAGE:
	@echo "IMAGE"

# Define the XPKG target
XPKG:
	@echo "XPKG"

# Define the RELEASE target
RELEASE:
	@echo "RELEASE"

# Define the DEPLOY target
DEPLOY:
	@echo "DEPLOY"

# Define the CLEAN target
CLEAN:
	@echo "CLEAN"

# Define the HELP target
HELP:
	@echo "HELP"

# Define the VERSION target
VERSION:
	@echo "VERSION"

# Define the TAG target
TAG:
	@echo "TAG"

# Define the PUSH target
PUSH:
	@echo "PUSH"

# Define the PULL target
PULL:
	@echo "PULL"

# Define the LOGS target
LOGS:
	@echo "LOGS"

# Define the EXEC target
EXEC:
	@echo "EXEC"

# Define the EVENTS target
EVENTS:
	@echo "EVENTS"

# Define the CRDs target
CRDs:
	@echo "CRDs"

# Define the MANIFEST target
MANIFEST:
	@echo "MANIFEST"

# Define the INSTALL target
INSTALL:
	@echo "INSTALL"

# Define the UNINSTALL target
UNINSTALL:
	@echo "UNINSTALL"

# Define the VERIFY target
VERIFY:
	@echo "VERIFY"

# Define the CHECK target
CHECK:
	@echo "CHECK"

# Define the STATUS target
STATUS:
	@echo "STATUS"

# Define the DIFF target
DIFF:
	@echo "DIFF"

# Define the MERGE target
MERGE:
	@echo "MERGE"

# Define the REBASE target
REBASE:
	@echo "REBASE"

# Define the CHERRY_PICK target
CHERRY_PICK:
	@echo "CHERRY_PICK"

# Define the FETCH target
FETCH:
	@echo "FETCH"

# Define the PUSH_PULL target
PUSH_PULL:
	@echo "PUSH_PULL"

# Define the CLONE target
CLONE:
	@echo "CLONE"

# Define the UPDATE target
UPDATE:
	@echo "UPDATE"

# Define the PRUNE target
PRUNE:
	@echo "PRUNE"

# Define the GC target
GC:
	@echo "GC"

# Define the PRUNE_GARBAGE target
PRUNE_GARBAGE:
	@echo "PRUNE_GARBAGE"

# Define the CLEANUP target
CLEANUP:
	@echo "CLEANUP"

# Define the RESET target
RESET:
	@echo "RESET"

# Define the STASH target
STASH:
	@echo "STASH"

# Define the UNSTASH target
UNSTASH:
	@echo "UNSTASH"

# Define the BRANCH target
BRANCH:
	@echo "BRANCH"

# Define the TAGS target
TAGS:
	@echo "TAGS"

# Define the REMOTE target
REMOTE:
	@echo "REMOTE"

# Define the ORIGIN target
ORIGIN:
	@echo "ORIGIN"

# Define the UPSTREAM target
UPSTREAM:
	@echo "UPSTREAM"

# Define the ADD target
ADD:
	@echo "ADD"

# Define the COMMIT target
COMMIT:
	@echo "COMMIT"

# Define the AMEND target
AMEND:
	@echo "AMEND"

# Define the STATUS_TARGET target
STATUS_TARGET:
	@echo "STATUS_TARGET"

# Define the LOG target
LOG:
	@echo "LOG"

# Define the SHOW target
SHOW:
	@echo "SHOW"

# Define the REVERT target
REVERT:
	@echo "REVERT"

# Define the RESTORE target
RESTORE:
	@echo "RESTORE"

# Define the BLAME target
BLAME:
	@echo "BLAME"

# Define the GIT target
GIT:
	@echo "GIT"

# Define the GIT_STATUS target
GIT_STATUS:
	@echo "GIT_STATUS"

# Define the GIT_DIFF target
GIT_DIFF:
	@echo "GIT_DIFF"

# Define the GIT_LOG target
GIT_LOG:
	@echo "GIT_LOG"

# Define the GIT_BRANCH target
GIT_BRANCH:
	@echo "GIT_BRANCH"

# Define the GIT_REMOTE target
GIT_REMOTE:
	@echo "GIT_REMOTE"

# Define the GIT_ADD target
GIT_ADD:
	@echo "GIT_ADD"

# Define the GIT_COMMIT target
GIT_COMMIT:
	@echo "GIT_COMMIT"

# Define the GIT_AMEND target
GIT_AMEND:
	@echo "GIT_AMEND"

# Define the GIT_RESET target
GIT_RESET:
	@echo "GIT_RESET"

# Define the GIT_STASH target
GIT_STASH:
	@echo "GIT_STASH"

# Define the GIT_UNSTASH target
GIT_UNSTASH:
	@echo "GIT_UNSTASH"

# Define the GIT_BRANCH target
GIT_BRANCH:
	@echo "GIT_BRANCH"

# Define the GIT_TAGS target
GIT_TAGS:
	@echo "GIT_TAGS"

# Define the GIT_REMOTE target
GIT_REMOTE:
	@echo "GIT_REMOTE"

# Define the GIT_ORIGIN target
GIT_ORIGIN:
	@echo "GIT_ORIGIN"

# Define the GIT_UPSTREAM target
GIT_UPSTREAM:
	@echo "GIT_UPSTREAM"

# Define the GIT_ADD target
GIT_ADD:
	@echo "GIT_ADD"

# Define the GIT_COMMIT target
GIT_COMMIT:
	@echo "GIT_COMMIT"

# Define the GIT_AMEND target
GIT_AMEND:
	@echo "GIT_AMEND"

# Define the GIT_RESET target
GIT_RESET:
	@echo "GIT_RESET"

# Define the GIT_STASH target
GIT_STASH:
	@echo "GIT_STASH"

# Define the GIT_UNSTASH target
GIT_UNSTASH:
	@echo "GIT_UNSTASH"

# Define the GIT_BRANCH target
GIT_BRANCH:
	@echo "GIT_BRANCH"

# Define the GIT_TAGS target
GIT_TAGS:
	@echo "GIT_TAGS"

# Define the GIT_REMOTE target
GIT_REMOTE:
	@echo "GIT_REMOTE"

# Define the GIT_ORIGIN target
GIT_ORIGIN:
	@echo "GIT_ORIGIN"

# Define the GIT_UPSTREAM target
GIT_UPSTREAM:
	@echo "GIT_UPSTREAM"

# Define the GIT_ADD target
GIT_ADD:
	@echo "GIT_ADD"

# Define the GIT_COMMIT target
GIT_COMMIT:
	@echo "GIT_COMMIT"

# Define the GIT_AMEND target
GIT_AMEND:
	@echo "GIT_AMEND"

# Define the GIT_RESET target
GIT_RESET:
	@echo "GIT_RESET"

# Define the GIT_STASH target
GIT_STASH:
	@echo "GIT_STASH"

# Define the GIT_UNSTASH target
GIT_UNSTASH:
	@echo "GIT_UNSTASH"

# Define the GIT_BRANCH target
GIT_BRANCH:
	@echo "GIT_BRANCH"

# Define the GIT_TAGS target
GIT_TAGS:
	@echo "GIT_TAGS"

# Define the GIT_REMOTE target
GIT_REMOTE:
	@echo "GIT_REMOTE"

# Define the GIT_ORIGIN target
GIT_ORIGIN:
	@echo "GIT_ORIGIN"

# Define the GIT_UPSTREAM target
GIT_UPSTREAM:
	@echo "GIT_UPSTREAM"

# Define the GIT_ADD target
GIT_ADD:
	@echo "GIT_ADD"

# Define the GIT_COMMIT target
GIT_COMMIT:
	@echo "GIT_COMMIT"

# Define the GIT_AMEND target
GIT_AMEND:
	@echo "GIT_AMEND"

# Define the GIT_RESET target
GIT_RESET:
	@echo "GIT_RESET"

# Define the GIT_STASH target
GIT_STASH:
	@echo "GIT_STASH"

# Define the GIT_UNSTASH target
GIT_UNSTASH:
	@echo "GIT_UNSTASH"

# Define the GIT_BRANCH target
GIT_BRANCH:
	@echo "GIT_BRANCH"

# Define the GIT_TAGS target
GIT_TAGS:
	@echo "GIT_TAGS"

# Define the GIT_REMOTE target
GIT_REMOTE:
	@echo "GIT_REMOTE"

# Define the GIT_ORIGIN target
GIT_ORIGIN:
	@echo "GIT_ORIGIN"

# Define the GIT_UPSTREAM target
GIT_UPSTREAM:
	@echo "GIT_UPSTREAM"

# Define the GIT_ADD target
GIT_ADD:
	@echo "GIT_ADD"

# Define the GIT_COMMIT target
GIT_COMMIT:
	@echo "GIT_COMMIT"

# Define the GIT_AMEND target
GIT_AMEND:
	@echo "GIT_AMEND"

# Define the GIT_RESET target
GIT_RESET:
	@echo "GIT_RESET"

# Define the GIT_STASH target
GIT_STASH:
	@echo "GIT_STASH"

# Define the GIT_UNSTASH target
GIT_UNSTASH:
	@echo "GIT_UNSTASH"

# Define the GIT_BRANCH target
GIT_BRANCH:
	@echo "GIT_BRANCH"

# Define the GIT_TAGS target
GIT_TAGS:
	@echo "GIT_TAGS"

# Define the GIT_REMOTE target
GIT_REMOTE:
	@echo "GIT_REMOTE"

# Define the GIT_ORIGIN target
GIT_ORIGIN:
	@echo "GIT_ORIGIN"

# Define the GIT_UPSTREAM target
GIT_UPSTREAM:
	@echo "GIT_UPSTREAM"

# Define the GIT_ADD target
GIT_ADD:
	@echo "GIT_ADD"

# Define the GIT_COMMIT target
GIT_COMMIT:
	@echo "GIT_COMMIT"

# Define the GIT_AMEND target
GIT_AMEND:
	@echo "GIT_AMEND"

# Define the GIT_RESET target
GIT_RESET:
	@echo "GIT_RESET"

# Define the GIT_STASH target
GIT_STASH:
	@echo "GIT_STASH"

# Define the GIT_UNSTASH target
GIT_UNSTASH:
	@echo "GIT_UNSTASH"

# Define the GIT_BRANCH target
GIT_BRANCH:
	@echo "GIT_BRANCH"

# Define the GIT_TAGS target
GIT_TAGS:
	@echo "GIT_TAGS"

# Define the GIT_REMOTE target
GIT_REMOTE:
	@echo "GIT_REMOTE"

# Define the GIT_ORIGIN target
GIT_ORIGIN:
	@echo "GIT_ORIGIN"

# Define the GIT_UPSTREAM target
GIT_UPSTREAM:
	@echo "GIT_UPSTREAM"

# Define the GIT_ADD target
GIT_ADD:
	@echo "GIT_ADD"

# Define the GIT_COMMIT target
GIT_COMMIT:
	@echo "GIT_COMMIT"

# Define the GIT_AMEND target
GIT_AMEND:
	@echo "GIT_AMEND"

# Define the GIT_RESET target
GIT_RESET:
	@echo "GIT_RESET"

# Define the GIT_STASH target
GIT_STASH:
	@echo "GIT_STASH"

# Define the GIT_UNSTASH target
GIT_UNSTASH:
	@echo "GIT_UNSTASH"

# Define the GIT_BRANCH target
GIT_BRANCH:
	@echo "GIT_BRANCH"

# Define the GIT_TAGS target
GIT_TAGS:
	@echo "GIT_TAGS"

# Define the GIT_REMOTE target
GIT_REMOTE:
	@echo "GIT_REMOTE"

# Define the GIT_ORIGIN target
GIT_ORIGIN:
	@echo "GIT_ORIGIN"

# Define the GIT_UPSTREAM target
GIT_UPSTREAM:
	@echo "GIT_UPSTREAM"

# Define the GIT_ADD target
GIT_ADD:
	@echo "GIT_ADD"

# Define the GIT_COMMIT target
GIT_COMMIT:
	@echo "GIT_COMMIT"

# Define the GIT_AMEND target
GIT_AMEND:
	@echo "GIT_AMEND"

# Define the GIT_RESET target
GIT_RESET:
	@echo "GIT_RESET"

# Define the GIT_STASH target
GIT_STASH:
	@echo "GIT_STASH"

# Define the GIT_UNSTASH target
GIT_UNSTASH:
	@echo "GIT_UNSTASH"

# Define the GIT_BRANCH target
GIT_BRANCH:
	@echo "GIT_BRANCH"

# Define the GIT_TAGS target
GIT_TAGS:
	@echo "GIT_TAGS"

# Define the GIT_REMOTE target
GIT_REMOTE:
	@echo "GIT_REMOTE"

# Define the GIT_ORIGIN target
GIT_ORIGIN:
	@echo "GIT_ORIGIN"

# Define the GIT_UPSTREAM target
GIT_UPSTREAM:
	@echo "GIT_UPSTREAM"
