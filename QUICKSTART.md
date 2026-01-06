# Quick Start - Compile and Run

GCC is confirmed working! Now let's compile and test the server.

## Step 1: Compile the Go Server

In your terminal (where gcc --version works), run:

```powershell
cd d:\full-stack\robo-streams\go-robo
$env:CGO_ENABLED=1
go build -o robo-server.exe
```

This will take a few minutes as it compiles robotgo with CGO.

**Expected:** `robo-server.exe` created successfully

## Step 2: Start the Server

```powershell
.\robo-server.exe
```

**Expected output:**
```
Starting Robo Streams Server...
WebRTC manager initialized
Server listening on http://localhost:8222
```

## Step 3: Start the Client

Open a NEW terminal and run:

```powershell
cd d:\full-stack\robo-streams\ctrl-ui
pnpm dev
```

**Expected:** Quasar dev server starts on http://localhost:9000

## Step 4: Test the Connection

1. Open browser to http://localhost:9000
2. You should see the Robo Streams UI
3. Server URL should show: `http://localhost:8222`
4. Click "Connect"
5. Wait for video stream to appear
6. Click on video to start controlling

## Troubleshooting

If compilation fails, make sure:
- You're in the terminal where `gcc --version` works
- CGO_ENABLED is set to 1
- You have enough disk space (robotgo is large)

If it succeeds, you should see `robo-server.exe` in the go-robo directory!
