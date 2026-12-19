package debugprint

import (
	"fmt"
	"os"
)

func Debugf(format string, args ...any) {
	if os.Getenv("DEBUG") != "" {
		fmt.Printf("[debug] "+format+"\n", args...)
	}
}
