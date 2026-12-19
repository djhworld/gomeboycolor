#ifndef GOMEBOYCOLOR_AUDIO_DARWIN_H
#define GOMEBOYCOLOR_AUDIO_DARWIN_H

#include <stddef.h>
#include <stdint.h>

typedef struct AudioOutput AudioOutput;

int32_t openAudioQueue(double playbackRate, AudioOutput **result);
void writeAudio(AudioOutput *output, const int16_t *samples, size_t count);
void closeAudio(AudioOutput *output);

#endif
