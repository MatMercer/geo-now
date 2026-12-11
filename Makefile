# Builds GeoWall and packages it as a self-contained macOS app, with libvips
# and its dependencies copied into the bundle.
#
#   make             build the geowall binary into build/
#   make run         build and run it
#   make test        run the tests
#   make app         build build/GeoWall.app (needs: brew install vips dylibbundler)
#   make dmg         build build/GeoWall.dmg: drag the app onto Applications
#                    to install (needs: brew install create-dmg)
#   make notarize    notarize and staple the app (needs a Developer ID, see below)
#   make clean       remove build/
#
# Signing: the app is signed ad hoc by default, which runs on this Mac but is
# blocked by Gatekeeper elsewhere. To distribute it, sign with a Developer ID
# certificate from your keychain and notarize with a notarytool profile
# (xcrun notarytool store-credentials <profile>):
#
#   make notarize SIGN_IDENTITY="Developer ID Application: Name (TEAMID)" NOTARY_PROFILE=<profile>

APP_NAME       := GeoWall
BIN_NAME       := geowall
BUNDLE_ID      := net.matbm.geowall
VERSION        ?= 0.1.0
BUILD_NUMBER   ?= $(shell git rev-list --count HEAD 2>/dev/null || echo 1)
SIGN_IDENTITY  ?= -
NOTARY_PROFILE ?=
GO             ?= go

BUILD    := build
BIN      := $(BUILD)/$(BIN_NAME)
APP      := $(BUILD)/$(APP_NAME).app
CONTENTS := $(APP)/Contents
ICNS     := $(BUILD)/$(APP_NAME).icns
DMG      := $(BUILD)/$(APP_NAME).dmg

# Homebrew keeps libarchive, a libvips dependency, out of pkg-config's default
# search path.
BREW_PREFIX := $(shell brew --prefix 2>/dev/null)
export PKG_CONFIG_PATH := $(BREW_PREFIX)/opt/libarchive/lib/pkgconfig:$(PKG_CONFIG_PATH)
export CGO_ENABLED := 1

# Hardened runtime and secure timestamps are required for notarization, but
# need a real identity: ad hoc signatures have no team for the runtime's
# library validation to check.
ifeq ($(SIGN_IDENTITY),-)
SIGN_FLAGS := --force --sign -
else
SIGN_FLAGS := --force --sign "$(SIGN_IDENTITY)" --options runtime --timestamp
endif

.PHONY: all build run test app dmg notarize clean FORCE

all: build

build: $(BIN)

$(BIN): FORCE
	$(GO) build -o $@ ./client

run: build
	./$(BIN)

test:
	$(GO) test $$($(GO) list ./... | grep -v /himawari)

# 1024 px source -> every size macOS asks for in an .icns.
$(ICNS): client/icon/app.png
	@rm -rf $(BUILD)/$(APP_NAME).iconset && mkdir -p $(BUILD)/$(APP_NAME).iconset
	@for s in 16 32 128 256 512; do \
		sips -z $$s $$s $< --out $(BUILD)/$(APP_NAME).iconset/icon_$${s}x$${s}.png >/dev/null; \
		sips -z $$((s*2)) $$((s*2)) $< --out $(BUILD)/$(APP_NAME).iconset/icon_$${s}x$${s}@2x.png >/dev/null; \
	done
	iconutil -c icns $(BUILD)/$(APP_NAME).iconset -o $@
	@rm -rf $(BUILD)/$(APP_NAME).iconset

app: build $(ICNS)
	@command -v dylibbundler >/dev/null || { echo "dylibbundler not found: brew install dylibbundler"; exit 1; }
	rm -rf $(APP)
	mkdir -p $(CONTENTS)/MacOS $(CONTENTS)/Resources $(CONTENTS)/Frameworks
	cp $(BIN) $(CONTENTS)/MacOS/$(APP_NAME)
	cp $(ICNS) $(CONTENTS)/Resources/$(APP_NAME).icns
	sed -e 's/@APP_NAME@/$(APP_NAME)/g' -e 's/@BUNDLE_ID@/$(BUNDLE_ID)/g' \
	    -e 's/@VERSION@/$(VERSION)/g' -e 's/@BUILD_NUMBER@/$(BUILD_NUMBER)/g' \
	    packaging/macos/Info.plist.in > $(CONTENTS)/Info.plist
	plutil -lint $(CONTENTS)/Info.plist
	# Copy libvips and every non-system library it needs into Frameworks and
	# point the binary and the copies at each other through @executable_path.
	dylibbundler --bundle-deps --no-codesign --overwrite-files --create-dir \
	    --fix-file $(CONTENTS)/MacOS/$(APP_NAME) \
	    --dest-dir $(CONTENTS)/Frameworks \
	    --install-path @executable_path/../Frameworks/
	packaging/macos/dedupe-rpaths.sh $(CONTENTS)/MacOS/$(APP_NAME) $(CONTENTS)/Frameworks/*.dylib
	# The app runs where its most demanding binary runs: Homebrew builds the
	# libraries for the macOS of the machine that installed them.
	@min=$$(for f in $(CONTENTS)/MacOS/$(APP_NAME) $(CONTENTS)/Frameworks/*.dylib; do \
		otool -l "$$f" | awk '/LC_BUILD_VERSION/ { b = 1 } b && /minos/ { print $$2; exit }'; \
	done | sort -V | tail -1); \
	plutil -replace LSMinimumSystemVersion -string "$$min" $(CONTENTS)/Info.plist && \
	echo "Minimum macOS: $$min"
	# Fail if anything still loads from Homebrew.
	@if otool -L $(CONTENTS)/MacOS/$(APP_NAME) $(CONTENTS)/Frameworks/*.dylib | grep -E '^\s+(/opt/homebrew|/usr/local)/'; then \
		echo "error: the bundle still references the libraries above"; exit 1; fi
	# Sign the libraries first, then the bundle that contains them.
	codesign $(SIGN_FLAGS) $(CONTENTS)/Frameworks/*.dylib
	codesign $(SIGN_FLAGS) $(APP)
	codesign --verify --strict --deep $(APP)
	@echo "Built $(APP) ($$(ls $(CONTENTS)/Frameworks | wc -l | tr -d ' ') bundled libraries, $$(du -sh $(APP) | cut -f1))"

dmg: app
	$(MAKE) dmg-only

notarize: app
	@[ "$(SIGN_IDENTITY)" != "-" ] || { echo "notarize needs SIGN_IDENTITY set to a Developer ID Application certificate"; exit 1; }
	@[ -n "$(NOTARY_PROFILE)" ] || { echo "notarize needs NOTARY_PROFILE (see: xcrun notarytool store-credentials)"; exit 1; }
	ditto -c -k --keepParent $(APP) $(BUILD)/$(APP_NAME)-notarize.zip
	xcrun notarytool submit $(BUILD)/$(APP_NAME)-notarize.zip --keychain-profile "$(NOTARY_PROFILE)" --wait
	xcrun stapler staple $(APP)
	rm -f $(BUILD)/$(APP_NAME)-notarize.zip
	$(MAKE) dmg-only

# Window background (660x470): the GOES photo, cropped to that shape at 2x,
# with the overlay drawn on top, at 1x and 2x in one TIFF so Finder picks the
# sharp one on Retina displays. The window is 94 points taller than the 400
# that hold the layout: the title, tab and status bars of recent Finder.
DMG_BG := $(BUILD)/dmg-background.tiff
$(DMG_BG): packaging/macos/dmg-background.jpg packaging/macos/dmg-overlay.svg
	@mkdir -p $(BUILD)
	vips copy "packaging/macos/dmg-overlay.svg[scale=2]" $(BUILD)/dmg-overlay@2x.png
	vips composite2 packaging/macos/dmg-background.jpg $(BUILD)/dmg-overlay@2x.png $(BUILD)/dmg-composite@2x.png over
	vips flatten $(BUILD)/dmg-composite@2x.png $(BUILD)/dmg-background@2x.png
	vips resize $(BUILD)/dmg-background@2x.png $(BUILD)/dmg-background.png 0.5
	tiffutil -cathidpicheck $(BUILD)/dmg-background.png $(BUILD)/dmg-background@2x.png -out $@
	rm -f $(BUILD)/dmg-overlay@2x.png $(BUILD)/dmg-composite@2x.png $(BUILD)/dmg-background.png $(BUILD)/dmg-background@2x.png

# Builds the dmg from the existing (maybe stapled) app without rebuilding it:
# a window with the app on the left, an arrow, and an Applications link on
# the right to drag it onto. create-dmg lays the window out through Finder,
# so the first run asks to let your terminal control Finder.
.PHONY: dmg-only
dmg-only: $(DMG_BG)
	@command -v create-dmg >/dev/null || { echo "create-dmg not found: brew install create-dmg"; exit 1; }
	rm -rf $(BUILD)/dmg $(DMG) && mkdir -p $(BUILD)/dmg
	ditto $(APP) $(BUILD)/dmg/$(APP_NAME).app
	create-dmg \
	    --volname $(APP_NAME) \
	    --volicon $(ICNS) \
	    --background $(DMG_BG) \
	    --window-pos 200 120 \
	    --window-size 660 494 \
	    --icon-size 128 \
	    --icon $(APP_NAME).app 180 190 \
	    --hide-extension $(APP_NAME).app \
	    --app-drop-link 480 190 \
	    --hdiutil-quiet \
	    $(DMG) $(BUILD)/dmg
	rm -rf $(BUILD)/dmg
ifneq ($(SIGN_IDENTITY),-)
	codesign --force --sign "$(SIGN_IDENTITY)" --timestamp $(DMG)
endif
	@echo "Built $(DMG) ($$(du -h $(DMG) | cut -f1))"

clean:
	rm -rf $(BUILD)

FORCE:
