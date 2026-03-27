ROOT_DIR := $(shell pwd)
BUILD_DIR := $(ROOT_DIR)/build
LIBDAVE_DIR := $(ROOT_DIR)/libdave/cpp

.PHONY: all clean test test-deps test-e2e

all: $(BUILD_DIR)/libdave.a

$(BUILD_DIR)/libdave.a: $(BUILD_DIR)
	cmake --build $(BUILD_DIR) --target libdave --config Release

$(BUILD_DIR): $(LIBDAVE_DIR)/CMakeLists.txt
	cmake -B$(BUILD_DIR) -S$(LIBDAVE_DIR) \
		-DCMAKE_BUILD_TYPE=Release \
		-DVCPKG_MANIFEST_DIR=$(LIBDAVE_DIR)/vcpkg-alts/openssl_3 \
		-DCMAKE_TOOLCHAIN_FILE=$(LIBDAVE_DIR)/vcpkg/scripts/buildsystems/vcpkg.cmake \
		-DBUILD_SHARED_LIBS=OFF \
		-DTESTING=OFF

test: $(BUILD_DIR)/libdave.a
	CGO_ENABLED=1 go test -v -count=1 ./dave/

test-deps: $(BUILD_DIR)/libdave.a
	cmake -B$(BUILD_DIR) -S$(LIBDAVE_DIR) \
		-DCMAKE_BUILD_TYPE=Release \
		-DVCPKG_MANIFEST_DIR=$(LIBDAVE_DIR)/vcpkg-alts/openssl_3 \
		-DCMAKE_TOOLCHAIN_FILE=$(LIBDAVE_DIR)/vcpkg/scripts/buildsystems/vcpkg.cmake \
		-DBUILD_SHARED_LIBS=OFF \
		-DTESTING=ON
	cmake --build $(BUILD_DIR) --target external_sender --config Release

test-e2e: test-deps
	CGO_ENABLED=1 go test -v -count=1 -tags e2e ./dave/

clean:
	rm -rf $(BUILD_DIR)
