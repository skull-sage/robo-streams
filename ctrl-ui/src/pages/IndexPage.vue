<template>
  <q-page class="desktop-control-page">
    <div class="page-container">
      <div class="sidebar">
        <ConnectionPanel
          :connection-status="connectionStatus"
          :ice-connection-state="iceConnectionState"
          :data-channel-state="dataChannelState"
          :error="error"
          @connect="handleConnect"
          @disconnect="handleDisconnect"
        />

        <q-card flat bordered class="q-mt-md">
          <q-card-section>
            <div class="text-h6">Instructions</div>
          </q-card-section>
          <q-separator />
          <q-card-section>
            <ol class="instructions-list">
              <li>Enter the server URL (e.g., http://192.168.1.100:8222)</li>
              <li>Click "Connect" to establish WebRTC connection</li>
              <li>Wait for the video stream to appear</li>
              <li>Click on the video to start controlling the remote desktop</li>
              <li>Use mouse and keyboard to control the remote machine</li>
              <li>Click again to stop controlling</li>
            </ol>
          </q-card-section>
        </q-card>
      </div>

      <div class="main-content">
        <StreamViewer
          :remote-stream="remoteStream"
          :control-service="control"
        />
      </div>
    </div>
  </q-page>
</template>

<script setup>
import { ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { useWebRTC } from '../app-main/composables/useWebRTC'
import { useControl } from '../app-main/composables/useControl'
import ConnectionPanel from '../app-main/components/connection/ConnectionPanel.vue'
import StreamViewer from '../app-main/components/stream/StreamViewer.vue'

const $q = useQuasar()

const serverUrl = ref('http://localhost:8222')

// WebRTC setup
const {
  connectionStatus,
  iceConnectionState,
  dataChannelState,
  remoteStream,
  error,
  connect,
  disconnect,
  getService
} = useWebRTC(serverUrl)

// Control setup
const control = useControl()

// Watch for WebRTC service changes and initialize control
watch(getService, (service) => {
  if (service) {
    control.initialize(service)
  }
})

const handleConnect = async (url) => {
  try {
    serverUrl.value = url
    await connect()

    $q.notify({
      type: 'positive',
      message: 'Connected to server',
      icon: 'check_circle'
    })
  } catch (err) {
    $q.notify({
      type: 'negative',
      message: `Connection failed: ${err.message}`,
      icon: 'error'
    })
  }
}

const handleDisconnect = () => {
  disconnect()

  $q.notify({
    type: 'info',
    message: 'Disconnected from server',
    icon: 'info'
  })
}
</script>

<style scoped lang="scss">
.desktop-control-page {
  height: 100%;
  padding: 0;
}

.page-container {
  display: flex;
  height: 100%;
  gap: 16px;
  padding: 16px;
}

.sidebar {
  width: 350px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
}

.main-content {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
}

.instructions-list {
  margin: 0;
  padding-left: 20px;

  li {
    margin-bottom: 8px;
    line-height: 1.5;
  }
}

@media (max-width: 1024px) {
  .page-container {
    flex-direction: column;
  }

  .sidebar {
    width: 100%;
  }
}
</style>
