// WebRTC Service for managing peer connections

import { WebRTCConfig, ICEConnectionState, DataChannelState } from '../types/webrtc'
import { ConnectionStatus } from '../types/events'

export class WebRTCService {
    constructor(serverUrl) {
        this.serverUrl = serverUrl
        this.peerConnection = null
        this.dataChannel = null
        this.remoteStream = null

        // Event callbacks
        this.onConnectionStateChange = null
        this.onICEConnectionStateChange = null
        this.onDataChannelStateChange = null
        this.onRemoteStream = null
        this.onError = null

        this.connectionStatus = ConnectionStatus.DISCONNECTED
    }

    async connect() {
        try {
            this.connectionStatus = ConnectionStatus.CONNECTING
            this._notifyConnectionStateChange(ConnectionStatus.CONNECTING)

            // Create peer connection
            const config = new WebRTCConfig()
            this.peerConnection = new RTCPeerConnection(config)

            // Set up event handlers
            this._setupPeerConnectionHandlers()

            // Create data channel for control events
            this.dataChannel = this.peerConnection.createDataChannel('control')
            this._setupDataChannelHandlers()

            // Create offer
            const offer = await this.peerConnection.createOffer()
            await this.peerConnection.setLocalDescription(offer)

            // Wait for ICE gathering to complete
            await this._waitForICEGathering()

            // Send offer to server
            const answer = await this._sendOffer(this.peerConnection.localDescription)

            // Set remote description
            await this.peerConnection.setRemoteDescription(new RTCSessionDescription(answer))

            console.log('WebRTC connection established')
        } catch (error) {
            console.error('Failed to connect:', error)
            this.connectionStatus = ConnectionStatus.FAILED
            this._notifyConnectionStateChange(ConnectionStatus.FAILED)
            this._notifyError(error)
            throw error
        }
    }

    disconnect() {
        if (this.dataChannel) {
            this.dataChannel.close()
            this.dataChannel = null
        }

        if (this.peerConnection) {
            this.peerConnection.close()
            this.peerConnection = null
        }

        this.remoteStream = null
        this.connectionStatus = ConnectionStatus.DISCONNECTED
        this._notifyConnectionStateChange(ConnectionStatus.DISCONNECTED)
    }

    sendData(data) {
        if (this.dataChannel && this.dataChannel.readyState === 'open') {
            const message = JSON.stringify(data)
            this.dataChannel.send(message)
            return true
        }
        console.warn('Data channel not open, cannot send data')
        return false
    }

    isConnected() {
        return this.connectionStatus === ConnectionStatus.CONNECTED &&
            this.dataChannel &&
            this.dataChannel.readyState === 'open'
    }

    _setupPeerConnectionHandlers() {
        this.peerConnection.oniceconnectionstatechange = () => {
            console.log('ICE connection state:', this.peerConnection.iceConnectionState)
            this._notifyICEConnectionStateChange(this.peerConnection.iceConnectionState)

            if (this.peerConnection.iceConnectionState === ICEConnectionState.CONNECTED ||
                this.peerConnection.iceConnectionState === ICEConnectionState.COMPLETED) {
                this.connectionStatus = ConnectionStatus.CONNECTED
                this._notifyConnectionStateChange(ConnectionStatus.CONNECTED)
            } else if (this.peerConnection.iceConnectionState === ICEConnectionState.FAILED) {
                this.connectionStatus = ConnectionStatus.FAILED
                this._notifyConnectionStateChange(ConnectionStatus.FAILED)
            } else if (this.peerConnection.iceConnectionState === ICEConnectionState.DISCONNECTED) {
                this.connectionStatus = ConnectionStatus.DISCONNECTED
                this._notifyConnectionStateChange(ConnectionStatus.DISCONNECTED)
            }
        }

        this.peerConnection.ontrack = (event) => {
            console.log('Received remote track')
            this.remoteStream = event.streams[0]
            this._notifyRemoteStream(this.remoteStream)
        }

        this.peerConnection.onicecandidate = (event) => {
            if (event.candidate) {
                console.log('ICE candidate:', event.candidate)
            }
        }
    }

    _setupDataChannelHandlers() {
        this.dataChannel.onopen = () => {
            console.log('Data channel opened')
            this._notifyDataChannelStateChange(DataChannelState.OPEN)
        }

        this.dataChannel.onclose = () => {
            console.log('Data channel closed')
            this._notifyDataChannelStateChange(DataChannelState.CLOSED)
        }

        this.dataChannel.onerror = (error) => {
            console.error('Data channel error:', error)
            this._notifyError(error)
        }
    }

    async _waitForICEGathering() {
        return new Promise((resolve) => {
            if (this.peerConnection.iceGatheringState === 'complete') {
                resolve()
            } else {
                const checkState = () => {
                    if (this.peerConnection.iceGatheringState === 'complete') {
                        this.peerConnection.removeEventListener('icegatheringstatechange', checkState)
                        resolve()
                    }
                }
                this.peerConnection.addEventListener('icegatheringstatechange', checkState)
            }
        })
    }

    async _sendOffer(offer) {
        const response = await fetch(`${this.serverUrl}/offer`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(offer)
        })

        if (!response.ok) {
            throw new Error(`Failed to send offer: ${response.statusText}`)
        }

        return await response.json()
    }

    _notifyConnectionStateChange(state) {
        if (this.onConnectionStateChange) {
            this.onConnectionStateChange(state)
        }
    }

    _notifyICEConnectionStateChange(state) {
        if (this.onICEConnectionStateChange) {
            this.onICEConnectionStateChange(state)
        }
    }

    _notifyDataChannelStateChange(state) {
        if (this.onDataChannelStateChange) {
            this.onDataChannelStateChange(state)
        }
    }

    _notifyRemoteStream(stream) {
        if (this.onRemoteStream) {
            this.onRemoteStream(stream)
        }
    }

    _notifyError(error) {
        if (this.onError) {
            this.onError(error)
        }
    }
}
