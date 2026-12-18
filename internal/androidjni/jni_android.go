//go:build android

// Package androidjni is the Go side of the app's Java bridge: it calls
// the classes of internal/androidjni/java (built into android-bridge.jar
// beside this file, which gogio packs into classes.dex) through the JNI
// gioui.org/app exposes (app.JavaVM, app.AppContext), and the Java side
// calls back through the exports of this package.
//
// Everything here runs only on Android, and nothing of it has been run on
// a device yet: compiled, unverified on device.
package androidjni

/*
#cgo LDFLAGS: -landroid

#include <stdlib.h>
#include <jni.h>

// The NDK types GetEnv's parameter JNIEnv** and the classic cast from
// void** warns; it is the documented usage.
#pragma clang diagnostic ignored "-Wincompatible-pointer-types"

static jint getEnv(JavaVM *vm, JNIEnv **env) {
	return (*vm)->GetEnv(vm, (void **)env, JNI_VERSION_1_6);
}
static jint attachThread(JavaVM *vm, JNIEnv **env) {
	JavaVMAttachArgs args;
	args.version = JNI_VERSION_1_6;
	args.name = NULL;
	args.group = NULL;
	return (*vm)->AttachCurrentThread(vm, (void **)env, &args);
}
static jint detachThread(JavaVM *vm) {
	return (*vm)->DetachCurrentThread(vm);
}
static void callStaticVoidA(JNIEnv *env, jclass c, jmethodID m, const jvalue *args) {
	(*env)->CallStaticVoidMethodA(env, c, m, args);
}
static jobject callObjectA(JNIEnv *env, jobject o, jmethodID m, const jvalue *args) {
	return (*env)->CallObjectMethodA(env, o, m, args);
}
static jmethodID getMethodID(JNIEnv *env, jclass c, const char *n, const char *s) {
	return (*env)->GetMethodID(env, c, n, s);
}
static jmethodID getStaticMethodID(JNIEnv *env, jclass c, const char *n, const char *s) {
	return (*env)->GetStaticMethodID(env, c, n, s);
}
static jclass getObjectClass(JNIEnv *env, jobject o) { return (*env)->GetObjectClass(env, o); }
static jobject newGlobalRef(JNIEnv *env, jobject o) { return (*env)->NewGlobalRef(env, o); }
static void deleteLocalRef(JNIEnv *env, jobject o) { (*env)->DeleteLocalRef(env, o); }
static jstring newString16(JNIEnv *env, const jchar *c, jsize len) { return (*env)->NewString(env, c, len); }
static const char *getStringUTFChars(JNIEnv *env, jstring s) { return (*env)->GetStringUTFChars(env, s, NULL); }
static void releaseStringUTFChars(JNIEnv *env, jstring s, const char *c) { (*env)->ReleaseStringUTFChars(env, s, c); }
static jboolean exceptionCheck(JNIEnv *env) { return (*env)->ExceptionCheck(env); }
static void exceptionDescribe(JNIEnv *env) { (*env)->ExceptionDescribe(env); }
static void exceptionClear(JNIEnv *env) { (*env)->ExceptionClear(env); }
*/
import "C"

import (
	"errors"
	"sync"
	"unicode/utf16"
	"unsafe"

	"gioui.org/app"
)

// jvalue is one call argument: the union's largest member fits in 64
// bits, so a Go uint64 stands in for it (as it does inside Gio).
type jvalue uint64

// noObject is a C.jobject's zero value, which an untyped nil can't be
// compared to.
var noObject C.jobject

var (
	bridgeOnce sync.Once
	bridgeErr  error
	// wazzapCls is com.whatst3t.wazzap.Wazzap, a global ref, with the
	// method IDs the bridge calls.
	wazzapCls C.jclass
	mStart    C.jmethodID
	mStop     C.jmethodID
	mNotify   C.jmethodID
	mCancel   C.jmethodID
	mPerm     C.jmethodID
	mBattery  C.jmethodID
)

// withEnv runs f with a JNIEnv, attaching this thread for the call if it
// isn't attached already.
func withEnv(f func(env *C.JNIEnv) error) error {
	// app.JavaVM hands out the pointer's bits as a uintptr; go through
	// its address so the conversion is checked (and vet passes).
	vm := app.JavaVM()
	jvm := (*C.JavaVM)(unsafe.Pointer(&vm))
	if jvm == nil {
		return errors.New("androidjni: no JVM")
	}
	var env *C.JNIEnv
	if r := C.getEnv(jvm, &env); r == 0 {
		return f(env)
	}
	if r := C.attachThread(jvm, &env); r != 0 {
		return errors.New("androidjni: attaching the thread failed")
	}
	defer C.detachThread(jvm)
	return f(env)
}

func varArgs(args []jvalue) *C.jvalue {
	return (*C.jvalue)(unsafe.Pointer(unsafe.SliceData(args)))
}

// javaString makes a Java string of str.
func javaString(env *C.JNIEnv, str string) C.jstring {
	chars := utf16.Encode([]rune(str))
	return C.newString16(env, (*C.jchar)(unsafe.Pointer(unsafe.SliceData(chars))), C.jsize(len(chars)))
}

// jarg is a Java object as a call argument.
func jarg(o C.jobject) jvalue { return jvalue(o) }

// initBridge looks the Wazzap class up in the app's class loader (JNI
// FindClass from a native thread sees only the boot class loader) and
// keeps its method IDs.
func initBridge(env *C.JNIEnv) error {
	ctx := C.jobject(app.AppContext())
	if ctx == noObject {
		return errors.New("androidjni: no app context")
	}
	clsCtx := C.getObjectClass(env, ctx)
	n0 := C.CString("getClassLoader")
	s0 := C.CString("()Ljava/lang/ClassLoader;")
	defer C.free(unsafe.Pointer(n0))
	defer C.free(unsafe.Pointer(s0))
	mLoader := C.getMethodID(env, clsCtx, n0, s0)
	if mLoader == nil {
		C.exceptionClear(env)
		return errors.New("androidjni: no getClassLoader")
	}
	var none []jvalue
	loader := C.callObjectA(env, ctx, mLoader, varArgs(none))
	if loader == noObject {
		C.exceptionClear(env)
		return errors.New("androidjni: no class loader")
	}
	clsLoader := C.getObjectClass(env, loader)
	n2 := C.CString("loadClass")
	s2 := C.CString("(Ljava/lang/String;)Ljava/lang/Class;")
	defer C.free(unsafe.Pointer(n2))
	defer C.free(unsafe.Pointer(s2))
	mLoad := C.getMethodID(env, clsLoader, n2, s2)
	if mLoad == nil {
		C.exceptionClear(env)
		return errors.New("androidjni: no loadClass")
	}
	name := javaString(env, "com.whatst3t.wazzap.Wazzap")
	defer C.deleteLocalRef(env, C.jobject(name))
	cls := C.callObjectA(env, loader, mLoad, varArgs([]jvalue{jvalue(name)}))
	if cls == noObject {
		C.exceptionDescribe(env)
		C.exceptionClear(env)
		return errors.New("androidjni: the Wazzap class didn't load (is android-bridge.jar in the APK?)")
	}
	wazzapCls = C.jclass(C.newGlobalRef(env, cls))
	cnames := []struct {
		id   *C.jmethodID
		name string
		sig  string
	}{
		{&mStart, "startService", "(Landroid/content/Context;)V"},
		{&mStop, "stopService", "(Landroid/content/Context;)V"},
		{&mNotify, "notify", "(Landroid/content/Context;ILjava/lang/String;Ljava/lang/String;Ljava/lang/String;ZZ)V"},
		{&mCancel, "cancel", "(Landroid/content/Context;I)V"},
		{&mPerm, "requestPermission", "(Landroid/app/Activity;)V"},
		{&mBattery, "requestIgnoreBatteryOptimizations", "(Landroid/content/Context;)V"},
	}
	for _, m := range cnames {
		n := C.CString(m.name)
		s := C.CString(m.sig)
		*m.id = C.getStaticMethodID(env, wazzapCls, n, s)
		C.free(unsafe.Pointer(n))
		C.free(unsafe.Pointer(s))
	}
	if mStart == nil || mStop == nil || mNotify == nil || mCancel == nil || mPerm == nil || mBattery == nil {
		C.exceptionDescribe(env)
		C.exceptionClear(env)
		return errors.New("androidjni: a method of Wazzap is missing")
	}
	return nil
}

// bridge initializes the bridge once.
func bridge() error {
	bridgeOnce.Do(func() {
		bridgeErr = withEnv(func(env *C.JNIEnv) error { return initBridge(env) })
	})
	return bridgeErr
}

// callVoid runs one of Wazzap's static void methods with the app context
// as its first argument and Java strings after it.
func callVoid(method C.jmethodID, strArgs ...string) error {
	if err := bridge(); err != nil {
		return err
	}
	return withEnv(func(env *C.JNIEnv) error {
		args := make([]jvalue, 0, 1+len(strArgs))
		args = append(args, jvalue(app.AppContext()))
		var refs []C.jobject
		for _, s := range strArgs {
			j := javaString(env, s)
			refs = append(refs, C.jobject(j))
			args = append(args, jarg(C.jobject(j)))
		}
		C.callStaticVoidA(env, wazzapCls, method, varArgs(args))
		for _, r := range refs {
			C.deleteLocalRef(env, r)
		}
		return javaErr(env)
	})
}

// javaErr reports a Java exception, cleared, as an error.
func javaErr(env *C.JNIEnv) error {
	if C.exceptionCheck(env) == 1 {
		C.exceptionDescribe(env)
		C.exceptionClear(env)
		return errors.New("androidjni: the Java call failed")
	}
	return nil
}

// noString is a C.jstring's zero value (see noObject).
var noString C.jstring

// goString reads a Java string.
func goString(env *C.JNIEnv, s C.jstring) string {
	if s == noString {
		return ""
	}
	c := C.getStringUTFChars(env, s)
	defer C.releaseStringUTFChars(env, s, c)
	return C.GoString(c)
}

// The Java side's calls: WazzapReceiver's notification buttons and
// WazzapService's end. They run on the Java thread that raised them.

//export Java_com_whatst3t_wazzap_WazzapReceiver_onReply
func Java_com_whatst3t_wazzap_WazzapReceiver_onReply(env *C.JNIEnv, class C.jclass, chat C.jstring, text C.jstring) {
	emit(Event{Kind: EventReply, ID: goString(env, chat), Text: goString(env, text)})
}

//export Java_com_whatst3t_wazzap_WazzapReceiver_onMarkRead
func Java_com_whatst3t_wazzap_WazzapReceiver_onMarkRead(env *C.JNIEnv, class C.jclass, chat C.jstring) {
	emit(Event{Kind: EventMarkRead, ID: goString(env, chat)})
}

//export Java_com_whatst3t_wazzap_WazzapReceiver_onOpen
func Java_com_whatst3t_wazzap_WazzapReceiver_onOpen(env *C.JNIEnv, class C.jclass, chat C.jstring) {
	emit(Event{Kind: EventOpen, ID: goString(env, chat)})
}

//export Java_com_whatst3t_wazzap_WazzapService_nativeStopped
func Java_com_whatst3t_wazzap_WazzapService_nativeStopped(env *C.JNIEnv, class C.jclass) {
	stopMu.Lock()
	if stoppedOnce == nil {
		stoppedOnce = make(chan struct{})
		close(stoppedOnce)
	}
	stopMu.Unlock()
	emit(Event{Kind: EventStopped})
}

// notifyRaw shows a message notification (Wazzap.notify): see Notify.
func notifyRaw(id int, chat, title, body string, silent, reply bool) error {
	if err := bridge(); err != nil {
		return err
	}
	return withEnv(func(env *C.JNIEnv) error {
		c := javaString(env, chat)
		t := javaString(env, title)
		b := javaString(env, body)
		args := []jvalue{
			jvalue(app.AppContext()), // Context
			jvalue(uint32(id)),       // int (the union's jint)
			jarg(C.jobject(c)),
			jarg(C.jobject(t)),
			jarg(C.jobject(b)),
			jvalue(b2j(silent)), // boolean (jboolean)
			jvalue(b2j(reply)),
		}
		C.callStaticVoidA(env, wazzapCls, mNotify, varArgs(args))
		C.deleteLocalRef(env, C.jobject(c))
		C.deleteLocalRef(env, C.jobject(t))
		C.deleteLocalRef(env, C.jobject(b))
		return javaErr(env)
	})
}

// cancelRaw takes a notification down (Wazzap.cancel).
func cancelRaw(id int) error {
	if err := bridge(); err != nil {
		return err
	}
	return withEnv(func(env *C.JNIEnv) error {
		args := []jvalue{jvalue(app.AppContext()), jvalue(uint32(id))}
		C.callStaticVoidA(env, wazzapCls, mCancel, varArgs(args))
		return javaErr(env)
	})
}

// permRaw asks for the notification permission from the view's Activity
// (Wazzap.requestPermission).
func permRaw(view uintptr) error {
	if err := bridge(); err != nil {
		return err
	}
	return withEnv(func(env *C.JNIEnv) error {
		args := []jvalue{jvalue(view)}
		C.callStaticVoidA(env, wazzapCls, mPerm, varArgs(args))
		return javaErr(env)
	})
}
