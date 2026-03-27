package dave

import "sync"

// Global log callback (daveSetLogSinkCallback has no userData parameter)
var (
	globalLogMu       sync.Mutex
	globalLogCallback func(severity LoggingSeverity, file string, line int, message string)
)
