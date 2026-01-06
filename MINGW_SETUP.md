# MinGW PATH Configuration Guide

## Issue
MinGW is installed, but `gcc` is not found in your PATH environment variable.

## Solution Steps

### Step 1: Find MinGW Installation

Run this PowerShell command to locate gcc.exe:
```powershell
Get-ChildItem C:\ -Recurse -Filter "gcc.exe" -ErrorAction SilentlyContinue | Select-Object -First 3 -ExpandProperty DirectoryName
```

### Step 2: Common Installation Locations

Check these directories:
- `C:\ProgramData\chocolatey\lib\mingw\tools\install\mingw64\bin`
- `C:\mingw64\bin`
- `C:\Program Files\mingw-w64\x86_64-*\mingw64\bin`
- `C:\msys64\mingw64\bin`

### Step 3: Add to PATH (Temporary)

Once you find the bin directory containing gcc.exe, add it to PATH:
```powershell
$env:PATH += ";C:\path\to\mingw64\bin"
```

Replace `C:\path\to\mingw64\bin` with the actual path you found.

### Step 4: Verify GCC Works

Test that gcc is now accessible:
```powershell
gcc --version
```

You should see output like:
```
gcc.exe (MinGW-W64 x86_64...) 12.2.0
```

### Step 5: Compile Go Server

Now try compiling again:
```powershell
cd d:\full-stack\robo-streams\go-robo
$env:CGO_ENABLED=1
go build -o robo-server.exe
```

## Alternative: Add to PATH Permanently

If you want to add MinGW to PATH permanently:

1. Open System Properties → Environment Variables
2. Under "System variables", find "Path"
3. Click "Edit"
4. Click "New"
5. Add the path to MinGW bin directory
6. Click OK on all dialogs
7. Restart your terminal

## Need Help?

If you can't find MinGW, you may need to reinstall it:
```powershell
choco uninstall mingw
choco install mingw
```

Then check `C:\ProgramData\chocolatey\lib\mingw\tools\install\mingw64\bin`
