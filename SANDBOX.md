# Sandbox limitations

This file tracks capabilities the development environment used for
task #107 (native mobile backend) and related work genuinely lacks --
not missing code, but missing hardware, SDKs, or system libraries that
no amount of `go build`/`go vet`/test-writing in this environment can
work around. Each entry below was hit, investigated, and disclosed in
`docs/ROADMAP.md`'s own phase-by-phase history at the point it was
found; this file collects them in one place rather than requiring a
reader to trawl the full changelog for them.

An entry here means: the relevant code either doesn't exist yet
because it couldn't be verified, or exists but has never been run
against the real capability it targets. It does not mean the
underlying feature is impossible -- only that finishing or verifying
it needs a different environment than this one.

## Limitations

1. **Android `.apk` build.** Investigated in task #107 Phase 28.
   `gogio` (`gioui.org/cmd/gogio`) is present in this environment's
   module cache and runs, but fails immediately with `gogio: please
   set ANDROID_HOME to the Android SDK path` -- no Android SDK is
   installed anywhere in this sandbox (confirmed by searching the
   filesystem for `android-sdk`/`android-ndk`/`aapt`/`android.jar`:
   nothing found). Going a layer deeper, a plain `CGO_ENABLED=1
   GOOS=android GOARCH=arm64 go build ./cmd/native` (skipping
   `gogio`'s own APK-packaging step entirely) also fails, two
   independent ways at once: `runtime/cgo`'s own `gcc_arm64.S`
   produces real GNU assembler syntax errors, because the `gcc` on
   `$PATH` is the host's own x86_64 toolchain, not an
   `aarch64-linux-android` cross-compiler; and `gcc_android.c`'s own
   `#include <android/log.h>` fails outright, since no Android NDK
   sysroot headers exist either. Gio's own `app` package requires cgo
   on Android for its real JNI bindings, so there is no `-tags` or
   `CGO_ENABLED=0` route around this. Needs a real environment with
   both the Android SDK (`ANDROID_HOME`) and NDK actually installed --
   several gigabytes, not something worth bootstrapping into this
   sandbox autonomously, and this environment's outbound network is
   proxied rather than suited to a download of that scale.

2. **iOS/macOS build.** Noted since task #107 Phase 0. Apple's own
   toolchain (Xcode) only runs on macOS -- a hard platform
   requirement, not a missing-package problem `apt-get` can fix. No
   iOS or macOS build/test work is possible in this sandbox at all, on
   any phase. Deferred to a real Mac by design.

3. **Voice/dictation (native).** Investigated in task #107 Phase 46,
   the native counterpart to task #116/#117. Confirmed no ALSA
   development headers (`pkg-config --exists alsa` fails), no
   `/usr/include/alsa`, no `arecord`/`aplay` binaries, and no
   `/proc/asound/cards` -- there is no audio hardware or audio library
   present in this container at all. A real `CGO_ENABLED=1` binding to
   any Go audio-capture library would have nothing to link against,
   and even a successful build could never be verified here (no
   microphone to capture from, no speaker to confirm playback). The
   web build's own browser-`SpeechRecognition`/`MediaRecorder`-based
   implementation (`editor/voice.go`/`editor/dictation.go`) remains
   the only real, tested implementation; a native port stays open,
   blocked on an environment with real audio I/O.

4. **Interactive/visual verification of the native app.** A recurring
   limitation across nearly every task #107 phase since Phase 5 (the
   first real `app.Window` entry point): this sandbox has no display,
   so `go run ./cmd/native` has never actually been run and watched on
   screen, and multi-instance scenarios (e.g. two native windows
   converging over a live sync relay, task #107 Phase 45) have never
   been observed directly either. Headless-GPU pixel-diff tests
   (`gioui.org/gpu/headless`, `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go
   test ./...`) are the substitute proof used throughout -- genuine
   evidence that something painted and differs by real content, not a
   guess at expected pixels -- but each phase that relies on this
   explicitly flags it as strong, not equivalent, to eyeballing the
   real window running interactively.

5. **Touch-drag-to-scroll (native).** Noted in task #107 Phase 26.
   `gesture.Scroll` supports touch drag/fling internally per its own
   upstream doc comment, and the same gesture handles both touch and
   mouse-wheel input -- but this sandbox has no touch input source to
   drive a real `pointer.Drag`-turned-scroll sequence through, so only
   mouse-wheel (`pointer.Scroll`) has actually been exercised and
   tested. The touch path is present but genuinely unverified.
