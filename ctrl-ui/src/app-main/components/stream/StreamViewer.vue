<template>
  <div class="stream-viewer">
    <div
      ref="videoContainer"
      class="video-container"
      @click="toggleCapture"
    >
      <video
        ref="videoElement"
        class="remote-video"
        autoplay
        playsinline
      ></video>

      <div v-if="!remoteStream" class="no-stream-overlay">
        <q-icon name="videocam_off" size="64px" color="grey-6" />
        <p class="text-grey-6">No stream available</p>
      </div>

      <div v-if="isCapturing" class="capture-indicator">
        <q-icon name="control_camera" size="24px" />
        <span>Controlling</span>
      </div>

      <div v-if="remoteStream && !isCapturing" class="click-to-control">
        <p>Click to start controlling</p>
      </div>
    </div>

    <div class="stream-info">
      <q-badge v-if="isCapturing" color="positive" class="q-mr-sm">
        <q-icon name="check_circle" size="xs" class="q-mr-xs" />
        Active
      </q-badge>
      <q-badge v-else color="grey" class="q-mr-sm">
        <q-icon name="radio_button_unchecked" size="xs" class="q-mr-xs" />
        Inactive
      </q-badge>
      <span class="text-caption">Events sent: {{ eventsSent }}</span>
    </div>
  </div>
</template>

<script setup>
import { ref, watch, onMounted } from 'vue'
import { useMouseCapture } from '../composables/useMouseCapture'
import { useKeyboardCapture } from '../composables/useKeyboardCapture'

const props = defineProps({
  remoteStream: {
    type: MediaStream,
    default: null
  },
  controlService: {
    type: Object,
    required: true
  }
})

const videoElement = ref(null)
const videoContainer = ref(null)
const eventsSent = ref(0)

// Set up mouse and keyboard capture
const mouseCapture = useMouseCapture(videoContainer, props.controlService)
const keyboardCapture = useKeyboardCapture(videoContainer, props.controlService)

const isCapturing = ref(false)

// Watch for remote stream changes
watch(() => props.remoteStream, (newStream) => {
  if (newStream && videoElement.value) {
    videoElement.value.srcObject = newStream
  }
})

// Watch for events sent
watch(() => props.controlService.eventsSent?.value, (newValue) => {
  if (newValue !== undefined) {
    eventsSent.value = newValue
  }
})

const toggleCapture = () => {
  if (!props.remoteStream || !props.controlService.isReady()) {
    return
  }

  isCapturing.value = !isCapturing.value

  if (isCapturing.value) {
    mouseCapture.startCapture()
    keyboardCapture.startCapture()
  } else {
    mouseCapture.stopCapture()
    keyboardCapture.stopCapture()
  }
}

onMounted(() => {
  if (props.remoteStream && videoElement.value) {
    videoElement.value.srcObject = props.remoteStream
  }
})
</script>

<style scoped lang="scss">
.stream-viewer {
  display: flex;
  flex-direction: column;
  height: 100%;
  width: 100%;
}

.video-container {
  position: relative;
  flex: 1;
  background: #000;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  cursor: pointer;
}

.remote-video {
  width: 100%;
  height: 100%;
  object-fit: contain;
}

.no-stream-overlay {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  text-align: center;
}

.capture-indicator {
  position: absolute;
  top: 16px;
  right: 16px;
  background: rgba(0, 0, 0, 0.7);
  color: white;
  padding: 8px 16px;
  border-radius: 4px;
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
}

.click-to-control {
  position: absolute;
  bottom: 24px;
  left: 50%;
  transform: translateX(-50%);
  background: rgba(0, 0, 0, 0.8);
  color: white;
  padding: 12px 24px;
  border-radius: 8px;
  font-size: 16px;
  pointer-events: none;
}

.stream-info {
  padding: 12px;
  background: rgba(0, 0, 0, 0.05);
  display: flex;
  align-items: center;
  gap: 8px;
}
</style>
