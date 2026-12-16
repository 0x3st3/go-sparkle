//go:build darwin
// +build darwin

// Package sparkle provides go bindings for Sparkle.
//
// Sparkle is a secure and reliable software update framework for Cocoa developers.
// See https://github.com/sparkle-project/Sparkle for more info.
package sparkle

/*
#cgo CFLAGS: -I ${SRCDIR}/Sparkle.framework
#cgo LDFLAGS: -F ${SRCDIR} -framework Sparkle -framework Foundation

#include <stdlib.h>

void sparkle_checkForUpdates();

void sparkle_checkForUpdatesInBackground();

void sparkle_installSilently();
void sparkle_cancelSilentInstall(const char*);

void sparkle_setAutomaticallyChecksForUpdates(int);
int sparkle_automaticallyChecksForUpdates();

void sparkle_setAutomaticallyDownloadsUpdates(int);
int sparkle_automaticallyDownloadsUpdates();

void sparkle_setUpdateCheckInterval(int);
double sparkle_updateCheckInterval();

void sparkle_checkForUpdateInformation();

void sparkle_setFeedURL(const char*);
void sparkle_setDynamicFeedURL(const char*);
const char* sparkle_feedURL();

void sparkle_setUserAgentString(const char*);
const char* sparkle_userAgentString();

void sparkle_setSendsSystemProfile(int);
int sparkle_sendsSystemProfile();

void sparkle_setDecryptionPassword(const char*);
const char* sparkle_decryptionPassword();

double sparkle_lastUpdateCheckDate();

void sparkle_resetUpdateCycle();

int sparkle_updateInProgress();

*/
import "C"

import (
	"math"
	"runtime"
	"sync"
	"time"
	"unsafe"

	_ "github.com/abemedia/go-sparkle/Sparkle.framework"
)

func init() {
	runtime.LockOSThread()
}

// Explicitly checks for updates and displays a progress dialog while doing so.
//
// This method is meant for a main menu item.
// Connect any menu item to this action in Interface Builder,
// and Sparkle will check for updates and report back its findings verbosely
// when it is invoked.
//
// This will find updates that the user has opted into skipping.
func CheckForUpdates() {
	C.sparkle_checkForUpdates()
}

// Checks for updates, but does not display any UI unless an update is found.
//
// This is meant for programmatically initating a check for updates. That is,
// it will display no UI unless it actually finds an update, in which case it
// proceeds as usual.
//
// If automatic downloading of updates it turned on and allowed, however,
// this will invoke that behavior, and if an update is found, it will be downloaded
// in the background silently and will be prepped for installation.
//
// This will not find updates that the user has opted into skipping.
func CheckForUpdatesInBackground() {
	C.sparkle_checkForUpdatesInBackground()
}

// InstallEvents reports how far InstallSilently got. Callbacks run on the main
// thread and must not block it.
type InstallEvents struct {
	// Downloading runs as the archive arrives. total is 0 until the size is known.
	Downloading func(downloaded, total uint64)
	// Extracting runs once the download is complete and Sparkle unpacks and verifies it.
	Extracting func()
	// Installing runs when the installer takes over; the app quits shortly after.
	Installing func()
	// Failed runs when the check ends without installing.
	Failed func(reason string)
}

var (
	installEventsMu sync.Mutex
	installEvents   InstallEvents
)

// InstallSilently checks the feed and, when it finds an update, downloads,
// installs and relaunches the app without showing any window. While Sparkle's
// installer already holds an update and waits for the app to quit, it asks the
// app to quit again and runs Installing, instead of starting a second session.
func InstallSilently(events InstallEvents) {
	installEventsMu.Lock()
	installEvents = events
	installEventsMu.Unlock()
	C.sparkle_installSilently()
}

// CancelSilentInstall ends a silent install that hasn't reached the installer, as when it
// stalls: Failed runs once with reason, and a check or download still running is cancelled so
// the next InstallSilently starts afresh. Once the installer has taken over it reports nothing.
func CancelSilentInstall(reason string) {
	cReason := C.CString(reason)
	defer C.free(unsafe.Pointer(cReason))
	C.sparkle_cancelSilentInstall(cReason)
}

func currentInstallEvents() InstallEvents {
	installEventsMu.Lock()
	defer installEventsMu.Unlock()
	return installEvents
}

//export goSparkleInstallDownloading
func goSparkleInstallDownloading(downloaded, total C.ulonglong) {
	if events := currentInstallEvents(); events.Downloading != nil {
		events.Downloading(uint64(downloaded), uint64(total))
	}
}

//export goSparkleInstallExtracting
func goSparkleInstallExtracting() {
	if events := currentInstallEvents(); events.Extracting != nil {
		events.Extracting()
	}
}

//export goSparkleInstallInstalling
func goSparkleInstallInstalling() {
	if events := currentInstallEvents(); events.Installing != nil {
		events.Installing()
	}
}

//export goSparkleInstallFailed
func goSparkleInstallFailed(reason *C.char) {
	if events := currentInstallEvents(); events.Failed != nil {
		events.Failed(C.GoString(reason))
	}
}

// Sets whether or not to check for updates automatically.
func SetAutomaticallyChecksForUpdates(check bool) {
	C.sparkle_setAutomaticallyChecksForUpdates(bool2int(check))
}

// Returns whether or not to check for updates automatically.
//
// Setting this property will persist in the host bundle's user defaults.
// The update schedule cycle will be reset in a short delay after the property's new value is set.
// This is to allow reverting this property without kicking off a schedule change immediately
func AutomaticallyChecksForUpdates() bool {
	return C.sparkle_automaticallyChecksForUpdates() != 0
}

// Sets whether or not updates can be automatically downloaded in the background.
//
// Note that automatic downloading of updates can be disallowed by the developer
// or by the user's system if silent updates cannot be done (eg: if they require authentication).
// In this case, `sparkle.GetAutomaticallyDownloadsUpdates` will return NO regardless of how this property is set.
//
// Setting this property will persist in the host bundle's user defaults.
func SetAutomaticallyDownloadsUpdates(check bool) {
	C.sparkle_setAutomaticallyDownloadsUpdates(bool2int(check))
}

// Returns whether or not updates can be automatically downloaded in the background.
//
// Note that automatic downloading of updates can be disallowed by the developer
// or by the user's system if silent updates cannot be done (eg: if they require authentication).
// In this case, -automaticallyDownloadsUpdates will return NO regardless of how this property is set.
func AutomaticallyDownloadsUpdates() bool {
	return C.sparkle_automaticallyDownloadsUpdates() != 0
}

// Sets the automatic update check interval.
//
// Setting this property will persist in the host bundle's user defaults.
// The update schedule cycle will be reset in a short delay after the property's new value is set.
// This is to allow reverting this property without kicking off a schedule change immediately
func SetUpdateCheckInterval(duration time.Duration) {
	C.sparkle_setUpdateCheckInterval(C.int(duration.Seconds()))
}

// Returns the current automatic update check interval.
func UpdateCheckInterval() time.Duration {
	return time.Duration(C.sparkle_updateCheckInterval()) * time.Second
}

// Begins a "probing" check for updates which will not actually offer to
// update to that version.
//
// However, the delegate methods
// SUUpdaterDelegate::updater:didFindValidUpdate: and
// SUUpdaterDelegate::updaterDidNotFindUpdate: will be called,
// so you can use that information in your UI.
//
// Updates that have been skipped by the user will not be found.
func CheckForUpdateInformation() {
	C.sparkle_checkForUpdateInformation()
}

// Sets the URL of the appcast used to download update information.
//
// Setting this property will persist in the host bundle's user defaults.
// If you don't want persistence, you may want to consider instead implementing
// SUUpdaterDelegate::feedURLStringForUpdater: or SUUpdaterDelegate::feedParametersForUpdater:sendingSystemProfile:
//
// This property must be called on the main thread.
// Sets the URL of the appcast returned by the updater delegate on each check.
//
// Unlike SetFeedURL this is not persisted to the host bundle's user defaults,
// so it is safe for feed URLs that carry a short-lived credential.
func SetDynamicFeedURL(url string) {
	u := C.CString(url)
	defer C.free(unsafe.Pointer(u))
	C.sparkle_setDynamicFeedURL(u)
}

func SetFeedURL(url string) {
	u := C.CString(url)
	defer C.free(unsafe.Pointer(u))
	C.sparkle_setFeedURL(u)
}

// Returns the URL of the appcast used to download update information.
func FeedURL() string {
	return C.GoString(C.sparkle_feedURL())
}

// Sets the user agent used when checking for updates.
func SetUserAgentString(ua string) {
	u := C.CString(ua)
	defer C.free(unsafe.Pointer(u))
	C.sparkle_setUserAgentString(u)
}

// Returns the user agent used when checking for updates.
func UserAgentString() string {
	return C.GoString(C.sparkle_userAgentString())
}

// Sets whether or not the user's system profile information is sent when checking for updates.
//
// Setting this property will persist in the host bundle's user defaults.
func SetSendsSystemProfile(check bool) {
	C.sparkle_setSendsSystemProfile(bool2int(check))
}

// Returns whether or not the user's system profile information is sent when checking for updates.
func SendsSystemProfile() bool {
	return C.sparkle_sendsSystemProfile() != 0
}

// Sets the decryption password used for extracting updates shipped as Apple Disk Images (dmg)
func SetDecryptionPassword(url string) {
	u := C.CString(url)
	defer C.free(unsafe.Pointer(u))
	C.sparkle_setDecryptionPassword(u)
}

// Returns the decryption password used for extracting updates shipped as Apple Disk Images (dmg)
func DecryptionPassword() string {
	return C.GoString(C.sparkle_decryptionPassword())
}

// Returns the date of last update check.
func LastUpdateCheckDate() time.Time {
	s, n := math.Modf(float64(C.sparkle_lastUpdateCheckDate()))
	return time.Unix(int64(s), int64(float64(time.Second)*n))
}

// Appropriately schedules or cancels the update checking timer according to
// the preferences for time interval and automatic checks.
//
// This call does not change the date of the next check,
// but only the internal NSTimer.
func ResetUpdateCycle() {
	C.sparkle_resetUpdateCycle()
}

// Returns whether or not an update is in progress.
func UpdateInProgress() bool {
	return C.sparkle_updateInProgress() != 0
}
