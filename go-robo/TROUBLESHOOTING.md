# Fixing Robotgo Build Errors

## The Problem

The errors you're seeing:
```
undefined: Bitmap
undefined: Move
undefined: Toggle
```

These indicate that **CGO is not enabled** when building. Robotgo requires CGO to compile its C code.

## Solution

### Step 1: Verify GCC is Available

In your terminal, run:
```powershell
gcc --version
```

You should see output like:
```
gcc.exe (x86_64-posix-seh-rev0, Built by MinGW-Builds project) 15.2.0
```

### Step 2: Enable CGO and Build

Run these commands **in the same terminal** where gcc works:

```powershell
cd d:\full-stack\robo-streams\go-robo

# Set CGO_ENABLED for this session
$env:CGO_ENABLED = "1"

# Verify it's set
go env CGO_ENABLED
# Should output: 1

# Now build
go build -o robo-server.exe
```

### Step 3: Alternative - One-Line Build

Or use this single command:
```powershell
$env:CGO_ENABLED="1"; go build -o robo-server.exe
```

### Step 4: If Still Failing

If you still get "gcc not found", your terminal session doesn't have GCC in PATH. Try:

1. **Open a NEW terminal** after installing MinGW
2. Or manually add MinGW to PATH:
   ```powershell
   # Find where gcc is installed
   where.exe gcc
   
   # Add that directory to PATH (example)
   $env:PATH += ";C:\path\to\mingw\bin"
   ```

## Expected Build Time

- First build: 3-5 minutes (robotgo is large)
- Subsequent builds: 30-60 seconds

## Success Indicator

When successful, you'll see `robo-server.exe` created:
```powershell
ls robo-server.exe
```

## Common Issues

### "gcc not found"
- GCC is not in PATH
- Open new terminal or add MinGW bin to PATH

### "undefined: Bitmap" (your current error)
- CGO is not enabled
- Make sure `$env:CGO_ENABLED = "1"` is set

### "cannot find -luser32"
- Missing Windows libraries
- Reinstall MinGW with all components

## Verification

After successful build, test the server:
```powershell
.\robo-server.exe
```

Should output:
```
Starting Robo Streams Server...
WebRTC manager initialized
Server listening on http://localhost:8222
```
