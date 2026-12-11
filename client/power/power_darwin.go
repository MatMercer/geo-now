package power

/*
#cgo LDFLAGS: -framework CoreGraphics
#include <CoreGraphics/CoreGraphics.h>

// Returns 1 when no online display is awake.
static int allDisplaysAsleep(void) {
	CGDirectDisplayID ids[32];
	uint32_t n = 0;
	if (CGGetOnlineDisplayList(32, ids, &n) != kCGErrorSuccess) {
		return 0;
	}
	for (uint32_t i = 0; i < n; i++) {
		if (!CGDisplayIsAsleep(ids[i])) {
			return 0;
		}
	}
	return 1;
}
*/
import "C"

func displaysAsleep() bool { return C.allDisplaysAsleep() != 0 }
