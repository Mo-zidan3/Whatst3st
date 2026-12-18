#ifndef WAZZAP_JNI_BRIDGE_H
#define WAZZAP_JNI_BRIDGE_H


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
static jobject callStaticObjectA(JNIEnv *env, jclass c, jmethodID m, const jvalue *args) {
	return (*env)->CallStaticObjectMethodA(env, c, m, args);
}
static jint callStaticIntA(JNIEnv *env, jclass c, jmethodID m, const jvalue *args) {
	return (*env)->CallStaticIntMethodA(env, c, m, args);
}
static jobjectArray newStringArray(JNIEnv *env, jsize n) {
	return (*env)->NewObjectArray(env, n, (*env)->FindClass(env, "java/lang/String"), NULL);
}
static void setStringArrayElement(JNIEnv *env, jobjectArray a, jsize i, jstring s) {
	(*env)->SetObjectArrayElement(env, a, i, s);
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

#endif
