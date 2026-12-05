/* Ban these APIs across the entire component, including control publication. */
#include "dsp_insert_internal.h"
#include <float.h>
#include <limits.h>
#include <stddef.h>
#include <string.h>
#pragma GCC poison malloc calloc realloc free aligned_alloc posix_memalign
#pragma GCC poison pthread_mutex_lock pthread_mutex_trylock pthread_mutex_unlock
#pragma GCC poison pthread_rwlock_rdlock pthread_rwlock_wrlock pthread_cond_wait
#pragma GCC poison pthread_cond_timedwait pthread_join sem_wait sem_timedwait
#pragma GCC poison open openat fopen read write close fprintf printf syscall ioctl
#pragma GCC poison mmap munmap poll select sleep usleep nanosleep clock_nanosleep
#pragma GCC poison clock_gettime dlsym dlopen dlclose
#include "dsp_insert.c"
int main(void) { return 0; }
