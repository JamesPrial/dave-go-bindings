package dave

/*
#cgo CFLAGS: -I${SRCDIR}/../libdave/cpp/includes
#cgo !darwin LDFLAGS: -L${SRCDIR}/../build -ldave -lstdc++ -lm
#cgo darwin LDFLAGS: -L${SRCDIR}/../build -ldave -lc++ -lm
#include <dave/dave.h>
*/
import "C"
