// WebRTC composable for Vue components

import { ref, onUnmounted } from 'vue'
import { WebRTCService } from '../services/webrtc/WebRTCService'
import { ConnectionStatus } from '../types/events'

export function useWebRTC(serverUrl) {
    const connectionStatus = ref(ConnectionStatus.DISCONNECTED)
    const iceConnectionState = ref('new')
    const dataChannelState = ref('closed')
    const remoteStream = ref(null)
    const error = ref(null)

    let webrtcService = null

    const connect = async () => {
        try {
            error.value = null
            webrtcService = new WebRTCService(serverUrl.value || serverUrl)

            // Set up event handlers
            webrtcService.onConnectionStateChange = (state) => {
                connectionStatus.value = state
            }

            webrtcService.onICEConnectionStateChange = (state) => {
                iceConnectionState.value = state
            }

            webrtcService.onDataChannelStateChange = (state) => {
                dataChannelState.value = state
            }

            webrtcService.onRemoteStream = (stream) => {
                remoteStream.value = stream
            }

            webrtcService.onError = (err) => {
                error.value = err
            }

            await webrtcService.connect()
        } catch (err) {
            error.value = err
            throw err
        }
    }

    const disconnect = () => {
        if (webrtcService) {
            webrtcService.disconnect()
            webrtcService = null
        }
        remoteStream.value = null
    }

    const isConnected = () => {
        return webrtcService && webrtcService.isConnected()
    }

    const getService = () => {
        return webrtcService
    }

    // Cleanup on component unmount
    onUnmounted(() => {
        disconnect()
    })

    return {
        connectionStatus,
        iceConnectionState,
        dataChannelState,
        remoteStream,
        error,
        connect,
        disconnect,
        isConnected,
        getService
    }
}
