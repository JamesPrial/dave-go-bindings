ROOT_DIR := $(shell pwd)
BUILD_DIR := $(ROOT_DIR)/build
LIBDAVE_DIR := $(ROOT_DIR)/libdave/cpp

.PHONY: all clean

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

clean:
	rm -rf $(BUILD_DIR)
