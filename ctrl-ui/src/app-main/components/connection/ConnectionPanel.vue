<template>
  <div class="connection-panel">
    <q-card flat bordered>
      <q-card-section>
        <div class="text-h6">Server Connection</div>
      </q-card-section>

      <q-separator />

      <q-card-section>
        <q-input
          v-model="serverUrl"
          label="Server URL"
          placeholder="http://localhost:8222"
          outlined
          dense
          :disable="isConnected"
          class="q-mb-md"
        >
          <template v-slot:prepend>
            <q-icon name="dns" />
          </template>
        </q-input>

        <div class="row q-gutter-sm">
          <q-btn
            v-if="!isConnected"
            color="primary"
            label="Connect"
            icon="link"
            :loading="isConnecting"
            @click="handleConnect"
            class="col"
          />
          <q-btn
            v-else
            color="negative"
            label="Disconnect"
            icon="link_off"
            @click="handleDisconnect"
            class="col"
          />
        </div>
      </q-card-section>

      <q-separator />

      <q-card-section>
        <div class="connection-status">
          <div class="status-item">
            <span class="status-label">Connection:</span>
            <q-badge :color="getStatusColor(connectionStatus)">
              {{ connectionStatus }}
            </q-badge>
          </div>

          <div class="status-item">
            <span class="status-label">ICE State:</span>
            <q-badge color="info">
              {{ iceConnectionState }}
            </q-badge>
          </div>

          <div class="status-item">
            <span class="status-label">Data Channel:</span>
            <q-badge :color="dataChannelState === 'open' ? 'positive' : 'grey'">
              {{ dataChannelState }}
            </q-badge>
          </div>
        </div>

        <q-banner v-if="error" class="bg-negative text-white q-mt-md" rounded>
          <template v-slot:avatar>
            <q-icon name="error" />
          </template>
          {{ error.message || error }}
        </q-banner>
      </q-card-section>
    </q-card>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { ConnectionStatus } from '../../types/events'

const props = defineProps({
  connectionStatus: {
    type: String,
    default: ConnectionStatus.DISCONNECTED
  },
  iceConnectionState: {
    type: String,
    default: 'new'
  },
  dataChannelState: {
    type: String,
    default: 'closed'
  },
  error: {
    type: [Error, String],
    default: null
  }
})

const emit = defineEmits(['connect', 'disconnect'])

const serverUrl = ref('http://localhost:8222')

const isConnected = computed(() => {
  return props.connectionStatus === ConnectionStatus.CONNECTED
})

const isConnecting = computed(() => {
  return props.connectionStatus === ConnectionStatus.CONNECTING
})

const handleConnect = () => {
  emit('connect', serverUrl.value)
}

const handleDisconnect = () => {
  emit('disconnect')
}

const getStatusColor = (status) => {
  switch (status) {
    case ConnectionStatus.CONNECTED:
      return 'positive'
    case ConnectionStatus.CONNECTING:
      return 'warning'
    case ConnectionStatus.FAILED:
      return 'negative'
    default:
      return 'grey'
  }
}
</script>

<style scoped lang="scss">
.connection-panel {
  width: 100%;
}

.connection-status {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.status-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.status-label {
  font-weight: 500;
  color: #666;
}
</style>
