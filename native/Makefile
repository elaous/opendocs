# opendocs/native (task #107's own mobile Gio backend) -- a separate Go
# module from editor/ (see go.mod's own replace directives, and the
# root .github/workflows/ci.yml's own doc comment for why this needs
# its own CI job rather than sharing editor/'s). Mirrors that job
# (native-tests) here so it can be run locally, same order -- most
# useful while CI itself is unavailable (billing/rate-limited).

.PHONY: check
check: build vet fmt-check test

.PHONY: build
build:
	go build ./...

.PHONY: vet
vet:
	go vet ./...

.PHONY: fmt-check
fmt-check:
	@fmt_out="$$(gofmt -l .)"; \
	if [ -n "$$fmt_out" ]; then \
		echo "gofmt would reformat:"; \
		echo "$$fmt_out"; \
		exit 1; \
	fi

# test runs the headless-GPU suite (gioui.org/gpu/headless) under Xvfb
# with Mesa's own software rasterizer -- the same
# LIBGL_ALWAYS_SOFTWARE=1/EGL_PLATFORM=surfaceless workaround
# README.md already documents for local dev without a real GPU (see
# docs/ROADMAP.md's own Phase 51/52/53 writeups). Needs the Linux
# build deps ci.yml's own native-tests job installs via apt --
# libx11-dev/libxkbcommon-dev/libwayland-dev/libvulkan-dev/... plus
# xvfb and Mesa's software rasterizer (libgl1-mesa-dri/libglx-mesa0) --
# not installed by this Makefile itself; see that job's own "Install
# Gio's Linux build deps + Xvfb + Mesa software rasterizer" step for
# the one-time apt-get command a fresh machine needs.
.PHONY: test
test:
	xvfb-run -a env LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless go test ./... -count=1
