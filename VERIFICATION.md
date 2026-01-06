# Verification Guide - Robo Streams

## Current Status

✅ **Implementation Complete**
- Go server code: Complete
- Vue/Quasar client: Complete  
- pnpm dependencies: Installing...

⚠️ **Server Compilation Issue**
The Go server requires CGO to compile robotgo, which needs C compilers.

## Prerequisites for Testing

### Windows (Current Platform)

**For Go Server:**
1. Install MinGW-w64:
   ```powershell
   # Option 1: Using Chocolatey
   choco install mingw
   
   # Option 2: Manual download
   # Download from: https://www.mingw-w64.org/downloads/
   ```

2. Enable CGO:
   ```powershell
   $env:CGO_ENABLED=1
   ```

3. Ensure MinGW is in PATH

**For Client:**
- Node.js 16+ ✅ (Already have pnpm)
- pnpm ✅ (Currently installing dependencies)

## Testing Steps

### Step 1: Compile Go Server

```bash
cd d:\full-stack\robo-streams\go-robo
$env:CGO_ENABLED=1
go build -o robo-server.exe
```

**Expected Output:** `robo-server.exe` created successfully

**If it fails:** Install MinGW-w64 first (see prerequisites above)

### Step 2: Start Go Server

```bash
cd d:\full-stack\robo-streams\go-robo
.\robo-server.exe
```

**Expected Output:**
```
Starting Robo Streams Server...
WebRTC manager initialized
Server listening on http://localhost:8222
```

### Step 3: Start Quasar Client

In a new terminal:
```bash
cd d:\full-stack\robo-streams\ctrl-ui
pnpm dev
```

**Expected Output:**
```
VITE v5.x.x  ready in xxx ms
➜  Local:   http://localhost:9000/
```

### Step 4: Test WebRTC Connection

1. Open browser to `http://localhost:9000`
2. You should see the Robo Streams UI with:
   - Connection panel on the left
   - Stream viewer on the right
3. Server URL should be pre-filled: `http://localhost:8222`
4. Click "Connect" button

**Expected Behavior:**
- Connection status changes: `disconnected` → `connecting` → `connected`
- ICE state changes: `new` → `checking` → `connected`
- Data channel state: `closed` → `open`
- Video stream appears showing your desktop

### Step 5: Test Mouse Control

1. Click on the video stream
2. "Controlling" indicator appears in top-right
3. Move your mouse over the video
4. **Expected:** Your actual mouse cursor moves on the server machine

### Step 6: Test Mouse Click

1. While controlling, click on the video
2. **Expected:** Click occurs at the corresponding position on server

### Step 7: Test Keyboard

1. While controlling, focus is on the video
2. Type some text
3. **Expected:** Text appears in a text editor on server (open Notepad first)

### Step 8: Test Keyboard Shortcuts

1. Press `Ctrl+A` while controlling
2. **Expected:** Select all action occurs on server

## Troubleshooting

### Server won't compile
**Error:** `undefined: Bitmap`, `undefined: Move`, etc.

**Solution:** 
1. Install MinGW-w64
2. Set `CGO_ENABLED=1`
3. Restart terminal and try again

### Client dependencies not installing
**Solution:** Wait for pnpm to finish, or run manually:
```bash
cd ctrl-ui
pnpm install
```

### WebRTC connection fails
**Check:**
1. Server is running on port 8222
2. No firewall blocking localhost
3. Browser console for errors (F12)

### Video doesn't appear
**Check:**
1. Wait 5-10 seconds for ICE negotiation
2. Check connection status shows "connected"
3. Check data channel state shows "open"
4. Verify server has screen capture permissions

### Mouse/keyboard not working
**Check:**
1. Click on video to start controlling
2. "Controlling" indicator should be visible
3. Data channel must be "open"
4. Check browser console for errors

## Performance Metrics to Check

- **FPS:** Should be around 30 FPS
- **Latency:** <100ms on localhost, <200ms on LAN
- **CPU Usage:** Server should use <20% CPU
- **Bandwidth:** 1-3 Mbps typical

## Remote Testing (LAN)

1. Find server's IP address:
   ```powershell
   ipconfig
   # Look for IPv4 Address
   ```

2. On another machine:
   - Access client at `http://<dev-machine-ip>:9000`
   - Enter server URL: `http://<server-ip>:8222`
   - Click Connect

3. Test all controls work remotely

## Success Criteria

✅ Server compiles and runs
✅ Client starts and loads UI
✅ WebRTC connection establishes
✅ Video stream appears
✅ Mouse control works
✅ Keyboard control works
✅ Works from remote machine on LAN

## Next Steps After Verification

1. Document any issues found
2. Test on different screen resolutions
3. Test multi-monitor scenarios
4. Consider adding authentication
5. Package as Electron app for distribution
