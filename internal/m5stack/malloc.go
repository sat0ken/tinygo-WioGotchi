//go:build m5stack

package m5stack

/*
#include <stddef.h>

// TinyGo's esp32 target links with --wrap=malloc (and calloc, realloc,
// free) for its Wi-Fi driver, which would define the wrappers. Without that
// driver nothing does, and the C side of tinyfs/fatfs fails to link; pass
// the calls straight through to TinyGo's own allocator.
void *__real_malloc(size_t size);
void *__real_calloc(size_t count, size_t size);
void *__real_realloc(void *ptr, size_t size);
void __real_free(void *ptr);

void *__wrap_malloc(size_t size) { return __real_malloc(size); }
void *__wrap_calloc(size_t count, size_t size) { return __real_calloc(count, size); }
void *__wrap_realloc(void *ptr, size_t size) { return __real_realloc(ptr, size); }
void __wrap_free(void *ptr) { __real_free(ptr); }
*/
import "C"
