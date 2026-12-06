//go:build darwin && cgo

package auth

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework LocalAuthentication -framework Foundation
#import <LocalAuthentication/LocalAuthentication.h>
#import <Foundation/Foundation.h>
#include <stdlib.h>

static int hv_biometric_available(void) {
    @autoreleasepool {
        LAContext *ctx = [[LAContext alloc] init];
        NSError *err = nil;
        if ([ctx canEvaluatePolicy:LAPolicyDeviceOwnerAuthenticationWithBiometrics error:&err]) {
            return 1;
        }
        return [ctx canEvaluatePolicy:LAPolicyDeviceOwnerAuthentication error:nil] ? 1 : 0;
    }
}

static int hv_evaluate_biometric(const char *reasonCStr, char **errOut) {
    @autoreleasepool {
        LAContext *ctx = [[LAContext alloc] init];
        NSError *checkErr = nil;
        if (![ctx canEvaluatePolicy:LAPolicyDeviceOwnerAuthentication error:&checkErr]) {
            if (errOut && checkErr) {
                *errOut = strdup([[checkErr localizedDescription] UTF8String]);
            }
            return 0;
        }

        NSString *reason = reasonCStr ? [NSString stringWithUTF8String:reasonCStr] : @"Unlock Health Vault";
        __block BOOL success = NO;
        __block NSError *evalErr = nil;
        dispatch_semaphore_t sema = dispatch_semaphore_create(0);

        [ctx evaluatePolicy:LAPolicyDeviceOwnerAuthentication
            localizedReason:reason
                      reply:^(BOOL ok, NSError * _Nullable error) {
            success = ok;
            evalErr = error;
            dispatch_semaphore_signal(sema);
        }];

        dispatch_semaphore_wait(sema, DISPATCH_TIME_FOREVER);
        if (!success && errOut && evalErr) {
            *errOut = strdup([[evalErr localizedDescription] UTF8String]);
        }
        return success ? 1 : 0;
    }
}
*/
import "C"

import (
	"errors"
	"unsafe"
)

// BiometricAvailable reports whether Touch ID or macOS owner authentication is available.
func BiometricAvailable() bool {
	return C.hv_biometric_available() == 1
}

// EvaluateBiometric prompts Touch ID (with macOS password fallback) and returns nil on success.
func EvaluateBiometric(reason string) error {
	cReason := C.CString(reason)
	defer C.free(unsafe.Pointer(cReason))

	var cErr *C.char
	if C.hv_evaluate_biometric(cReason, &cErr) == 1 {
		return nil
	}
	if cErr != nil {
		defer C.free(unsafe.Pointer(cErr))
		return errors.New(C.GoString(cErr))
	}
	return errors.New("аутентификация отменена")
}
