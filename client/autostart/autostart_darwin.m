#import <Foundation/Foundation.h>
#import <ServiceManagement/ServiceManagement.h>
#include <stdlib.h>
#include <string.h>

static char *copyError(NSError *e) {
	const char *msg = e.localizedDescription.UTF8String;
	return strdup(msg ? msg : "unknown error");
}

int smAvailable(void) {
	if (@available(macOS 13.0, *)) {
		return 1;
	}
	return 0;
}

// smStatus returns the SMAppServiceStatus of the main app, or -1 before
// macOS 13.
int smStatus(void) {
	if (@available(macOS 13.0, *)) {
		return (int)SMAppService.mainAppService.status;
	}
	return -1;
}

int smRegister(char **err) {
	if (@available(macOS 13.0, *)) {
		NSError *e = nil;
		if ([SMAppService.mainAppService registerAndReturnError:&e]) {
			return 1;
		}
		*err = copyError(e);
		return 0;
	}
	*err = strdup("login items need macOS 13 or later");
	return 0;
}

int smUnregister(char **err) {
	if (@available(macOS 13.0, *)) {
		NSError *e = nil;
		if ([SMAppService.mainAppService unregisterAndReturnError:&e]) {
			return 1;
		}
		*err = copyError(e);
		return 0;
	}
	*err = strdup("login items need macOS 13 or later");
	return 0;
}

void smOpenLoginItemsSettings(void) {
	if (@available(macOS 13.0, *)) {
		[SMAppService openSystemSettingsLoginItems];
	}
}
