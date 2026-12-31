# vim: set smartindent ts=4:

# SPDX-FileCopyrightText: 2027 The goreca contributors.
# SPDX-License-Identifier: MPL-2.0

# Release tooling: executables with the release version, manual pages and
# distribution packages (deb, rpm). It is NOT needed to build goreca, a
# plain "go build" or "go install github.com/AlphaOne1/goreca@latest" works
# without it.

define uppercase
$(shell echo "$(1)" | tr '[:lower:]' '[:upper:]')
endef

PROJECT_NAME:=		goreca
PROJECT_NAME_UC:=	$(call uppercase,$(PROJECT_NAME))
EXEC_PREFIX:=		goreca
PACKAGE_NAME:=		$(EXEC_PREFIX)
MODULE:=			$(shell go list -m)
# development tools (gotestsum, nfpm) are pinned in their own module, so that
# neither the goreca command nor users of its library inherit their
# dependencies
GOTOOL:=			go tool -modfile=tools/go.mod
IGOOS:=				$(shell go env GOOS)
IGOARCH:=			$(shell go env GOARCH)
EXEC_SUFFIX=		$(if $(filter windows,$(IGOOS)),.exe,)
ICGO_ENABLED=		$(if $(CGO_ENABLED),$(CGO_ENABLED),0)

# recognize if git is available and set IBUILDTAG accordingly
GIT_AVAILABLE := $(if $(shell git status 2>/dev/null),yes,no)
ifeq ($(GIT_AVAILABLE),yes)
	IBUILDTAG :=  $(or $(strip $(shell git describe --tags 2>/dev/null)),v0.0.0)
	GIT_REF_DATE:=$(strip $(shell git log -1 --date=format:"%B %Y" --format="%ad" 2>/dev/null))
endif
IBUILDTAG?=		v0.0.0
GIT_REF_DATE:=	$(or $(GIT_REF_DATE),$(strip $(shell date +"%B %Y")))

ifdef DEBUG
$(info PROJECT_NAME:  $(PROJECT_NAME))
$(info EXEC_PREFIX:   $(EXEC_PREFIX))
$(info EXEC_SUFFIX:   $(EXEC_SUFFIX))
$(info MODULE:        $(MODULE))
$(info IGOOS:         $(IGOOS))
$(info IGOARCH:       $(IGOARCH))
$(info ICGO_ENABLED:  $(ICGO_ENABLED))
$(info GIT_AVAILABLE: $(GIT_AVAILABLE))
$(info IBUILDTAG:     $(IBUILDTAG))
$(info GIT_REF_DATE:  $(GIT_REF_DATE))
endif

MANPAGES:=		$(patsubst %.tmpl,%.gz,$(wildcard man/*.1.tmpl))
SOURCES_FMT:=	{{ range .GoFiles    }} {{$$.Dir}}/{{.}} {{ end }}
EMBED_FMT:=		{{ range .EmbedFiles }} {{$$.Dir}}/{{.}} {{ end }}
SOURCES:=		$(shell go list -f "$(SOURCES_FMT)$(EMBED_FMT)" ./...) go.mod $(wildcard go.sum)
# distribution packages, named <package>_<version>_<os>_<arch>.<type>
PACKAGE_BASE:=	$(PACKAGE_NAME)_$(IBUILDTAG)_$(IGOOS)_$(IGOARCH)

.PHONY: all clean fuzz man package test testreport
.DELETE_ON_ERROR:

all: $(EXEC_PREFIX)-$(IGOOS)-$(IGOARCH)$(EXEC_SUFFIX)
man: $(MANPAGES)
package: $(PACKAGE_BASE).deb $(PACKAGE_BASE).rpm

%.gz: %
	gzip -k -f -9 -n $<

# fail early with a clear message if a required program is missing
define require
$(if $(shell command -v $(1) 2>/dev/null),,$(error $(1) is required but was not found$(if $(2), ($(2)))))
endef

define osName
$(firstword $(subst -, ,$(patsubst $(EXEC_PREFIX)-%,%,$(basename $(1)))))
endef

define archName
$(word 2,$(subst -, ,$(patsubst $(EXEC_PREFIX)-%,%,$(basename $(1)))))
endef

define validName
$(if $(filter-out 2,$(words $(subst -, ,$(patsubst $(EXEC_PREFIX)-%,%,$(basename $(1)))))),\
	$(error Invalid executable name '$(strip $(1))'; expected pattern '$(EXEC_PREFIX)-<os>-<arch>'))
endef

$(EXEC_PREFIX)-%: $(SOURCES)
	$(call validName,$@)
	GOOS="$(call osName,$@)"													\
	GOARCH="$(call archName,$@)"												\
	CGO_ENABLED="$(ICGO_ENABLED)"												\
	go build -trimpath															\
			-ldflags "-s -w -X $(MODULE)/internal/version.Override=$(IBUILDTAG)"\
			-o $@ .

# only the listed variables are substituted, other $ signs stay untouched
man/%.1: man/%.1.tmpl
	$(call require,envsubst,from GNU gettext)
	GIT_REF_DATE="$(GIT_REF_DATE)"			\
	GIT_TAG="$(IBUILDTAG)"					\
	EXEC_PREFIX="$(EXEC_PREFIX)"			\
	PROJECT_NAME="$(PROJECT_NAME)"			\
	PROJECT_NAME_UC="$(PROJECT_NAME_UC)"	\
	envsubst '$${GIT_REF_DATE} $${GIT_TAG} $${EXEC_PREFIX} $${PROJECT_NAME} $${PROJECT_NAME_UC}' < $< > $@

nfpm-%.yaml: nfpm.yaml.tmpl
	$(call require,envsubst,from GNU gettext)
	TARGET_OS="$(word 1,$(subst -, ,$*))"	\
	TARGET_ARCH="$(word 2,$(subst -, ,$*))"	\
	TARGET_VERSION="$(IBUILDTAG)"			\
	EXEC_PREFIX="$(EXEC_PREFIX)"			\
	EXEC_SUFFIX="$(EXEC_SUFFIX)"			\
	PACKAGE_NAME="$(PACKAGE_NAME)"			\
	PROJECT_NAME="$(PROJECT_NAME)"			\
	envsubst '$${TARGET_OS} $${TARGET_ARCH} $${TARGET_VERSION} $${EXEC_PREFIX} $${EXEC_SUFFIX} $${PACKAGE_NAME} $${PROJECT_NAME}' < $< > $@

# nfpm runs on the build host, so GOOS and GOARCH of the target are cleared
$(PACKAGE_BASE).%: nfpm-$(IGOOS)-$(IGOARCH).yaml $(EXEC_PREFIX)-$(IGOOS)-$(IGOARCH)$(EXEC_SUFFIX) $(MANPAGES)
	$(if $(filter deb rpm,$*),,$(error Package type $* not supported))
	GOOS= GOARCH= $(GOTOOL) nfpm package --config $< --packager $* --target $@

test:
	go test ./...

testreport:
	$(GOTOOL) gotestsum --junitfile junit.xml --	\
		-race									\
		-v ./...								\
		--covermode=atomic						\
		--coverpkg=./...						\
		--coverprofile=coverage.txt

fuzz:
	go test -fuzz=FuzzSource -fuzztime="30s" -fuzzminimizetime="10s" -run "^$$" ./internal/fmtcheck
	go test -fuzz=FuzzParseReport -fuzztime="30s" -fuzzminimizetime="10s" -run "^$$" ./internal/lint

clean:
	@-rm -vrf	$(EXEC_PREFIX)-*-*									\
				nfpm-*.yaml											\
				$(patsubst %.tmpl,%,$(wildcard man/*.1.tmpl))		\
				$(MANPAGES)											\
				$(PACKAGE_NAME)_*.deb $(PACKAGE_NAME)_*.rpm			\
				junit.xml coverage.txt	| sed -E s/"(.*)"/"cleaning \\1"/
