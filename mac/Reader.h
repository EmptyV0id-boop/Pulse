#include <stdint.h>
typedef struct {
    uint64_t busy, idle, memory, compressed, input, output, readBytes, writtenBytes;
    int gpu, networkOK, diskOK;
} PulseSample;
PulseSample pulseRead(void);
uint64_t pulseFootprint(int pid);
