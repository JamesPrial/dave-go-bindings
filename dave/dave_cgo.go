package dave

/*
#cgo CFLAGS: -I${SRCDIR}/../libdave/cpp/includes
#cgo !darwin LDFLAGS: -L${SRCDIR}/../build -L${SRCDIR}/../build/vcpkg_installed/arm64-osx/lib -ldave -lmlspp -lbytes -ltls_syntax -lhpke -lcrypto -lssl -lstdc++ -lm
#cgo darwin LDFLAGS: -L${SRCDIR}/../build -L${SRCDIR}/../build/vcpkg_installed/arm64-osx/lib -ldave -lmlspp -lbytes -ltls_syntax -lhpke -lcrypto -lssl -lc++ -lm
#include <dave/dave.h>
*/
import "C"
