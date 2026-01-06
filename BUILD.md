# Build Instructions - Run in Your Terminal

Since GCC is working in your terminal, please run these commands there:

## Build the Go Server

```powershell
cd d:\full-stack\robo-streams\go-robo
$env:CGO_ENABLED=1
go build -o robo-server.exe
```

**This will take 2-5 minutes** as it compiles robotgo with all C dependencies.

## What to Expect

You'll see output like:
```
# github.com/go-vgo/robotgo
[Building C files...]
[Linking...]
```

## If Successful

You should see `robo-server.exe` created in the go-robo directory.

Check with:
```powershell
ls robo-server.exe
```

## If It Fails

Common issues:
1. **"gcc not found"** - Make sure you're in the terminal where `gcc --version` works
2. **"undefined reference"** - Missing MinGW libraries, reinstall MinGW
3. **Out of memory** - robotgo is large, close other applications

## After Successful Build

Run the server:
```powershell
.\robo-server.exe
```

You should see:
```
Starting Robo Streams Server...
WebRTC manager initialized
Server listening on http://localhost:8222
```

Then we can start the client and test!
