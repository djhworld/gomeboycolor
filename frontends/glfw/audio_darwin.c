#include "audio_darwin.h"

#include <AudioToolbox/AudioToolbox.h>
#include <errno.h>
#include <stdbool.h>
#include <pthread.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>

enum {
	stereoChannels = 2,
	queueBufferFrames = 512,
	ringCapacity = 4096 * stereoChannels
};

struct AudioOutput {
	AudioQueueRef queue;
	pthread_mutex_t mutex;
	size_t readPosition;
	size_t bufferedSamples;
	int16_t samples[ringCapacity];
};

static void refillQueueBuffer(void *context, AudioQueueRef queue, AudioQueueBufferRef buffer) {
	AudioOutput *output = context;
	int16_t *destination = buffer->mAudioData;
	const size_t bufferSamples = queueBufferFrames * stereoChannels;

	pthread_mutex_lock(&output->mutex);
	size_t samplesToRead = output->bufferedSamples < bufferSamples ? output->bufferedSamples : bufferSamples;
	for (size_t i = 0; i < samplesToRead; i++) {
		destination[i] = output->samples[output->readPosition++ % ringCapacity];
	}
	output->bufferedSamples -= samplesToRead;
	pthread_mutex_unlock(&output->mutex);

	// AudioQueue still needs a full buffer when emulation is between frames.
	memset(destination + samplesToRead, 0, (bufferSamples - samplesToRead) * sizeof(int16_t));
	buffer->mAudioDataByteSize = bufferSamples * sizeof(int16_t);
	AudioQueueEnqueueBuffer(queue, buffer, 0, NULL);
}

int32_t openAudioQueue(double playbackRate, AudioOutput **result) {
	AudioOutput *output = calloc(1, sizeof(*output));
	if (output == NULL) {
		return ENOMEM;
	}
	int mutexError = pthread_mutex_init(&output->mutex, NULL);
	if (mutexError != 0) {
		free(output);
		return mutexError;
	}

	AudioStreamBasicDescription format = {
		.mSampleRate = playbackRate,
		.mFormatID = kAudioFormatLinearPCM,
		.mFormatFlags = kAudioFormatFlagIsSignedInteger | kAudioFormatFlagIsPacked,
		.mBytesPerPacket = stereoChannels * sizeof(int16_t),
		.mFramesPerPacket = 1,
		.mBytesPerFrame = stereoChannels * sizeof(int16_t),
		.mChannelsPerFrame = stereoChannels,
		.mBitsPerChannel = 16
	};

	OSStatus status = AudioQueueNewOutput(&format, refillQueueBuffer, output, NULL, NULL, 0, &output->queue);
	if (status != noErr) {
		goto fail;
	}

	// Prime three buffers with silence before starting the device.
	for (int i = 0; i < 3; i++) {
		AudioQueueBufferRef buffer;
		const UInt32 bytes = queueBufferFrames * format.mBytesPerFrame;
		status = AudioQueueAllocateBuffer(output->queue, bytes, &buffer);
		if (status != noErr) {
			goto fail;
		}
		memset(buffer->mAudioData, 0, bytes);
		buffer->mAudioDataByteSize = bytes;
		status = AudioQueueEnqueueBuffer(output->queue, buffer, 0, NULL);
		if (status != noErr) {
			goto fail;
		}
	}

	status = AudioQueueStart(output->queue, NULL);
	if (status == noErr) {
		*result = output;
		return status;
	}

fail:
	if (output->queue != NULL) {
		AudioQueueDispose(output->queue, true);
	}
	pthread_mutex_destroy(&output->mutex);
	free(output);
	return status;
}

void writeAudio(AudioOutput *output, const int16_t *samples, size_t count) {
	if (count > ringCapacity) {
		samples += count - ringCapacity;
		count = ringCapacity;
	}
	pthread_mutex_lock(&output->mutex);
	// Keep the newest samples if emulation runs ahead of playback.
	if (output->bufferedSamples + count > ringCapacity) {
		size_t samplesToDrop = output->bufferedSamples + count - ringCapacity;
		output->readPosition += samplesToDrop;
		output->bufferedSamples -= samplesToDrop;
	}
	size_t writePosition = output->readPosition + output->bufferedSamples;
	for (size_t i = 0; i < count; i++) {
		output->samples[(writePosition + i) % ringCapacity] = samples[i];
	}
	output->bufferedSamples += count;
	pthread_mutex_unlock(&output->mutex);
}

void closeAudio(AudioOutput *output) {
	AudioQueueDispose(output->queue, true);
	pthread_mutex_destroy(&output->mutex);
	free(output);
}
