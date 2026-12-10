
# latest known version
VTAG  := $(shell \
	git describe --abbrev=0 2>/dev/null | \
	sed 's:^v::' \
)
ifeq ($(VTAG),)
	VTAG := devel
endif

# current version, if any
CTAG := $(shell \
	git tag --points-at HEAD 2>/dev/null | \
	sed 's:^v::' \
)

# revision
VREV  := $(shell \
	git log --pretty=format:'%ad-%h' -n1 --date=format:%Y%m%d \
)

all: dist

deps:
	npm i

docs:
	@npm run docs

dist:
	@# build
	npm run build
	@# append release to index.html
	@echo '<!--'" v: $(VTAG); r: $(VREV) "'-->' >> \
		./dist/kion/index.html
	@# clean up archive
	@rm -fr ./dist/kion-*.tar.gz
	@# make archive
	@tar czf ./dist/kion-latest.tar.gz ./dist/kion
	@# make release archive
	@if [ x$(VTAG) = x$(CTAG) ]; then \
		cp -fr ./dist/kion-latest.tar.gz \
			./dist/kion-$(VTAG).tar.gz; \
	fi
	@# create docs
	@# npm run docs

lint:
	npm run lint

tests: lint
	@npm run test
	@mv -f ./docs/coverage/clover.xml ./docs/coverage/coverage.xml

check: tests

.PHONY: docs dist
