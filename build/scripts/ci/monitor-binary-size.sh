#!/bin/bash
set -euo pipefail

# Reference sizes in MB (from user query)
declare -A REF_SIZES
REF_SIZES["renbrowser-android-universal-signed.apk"]=11.7
REF_SIZES["renbrowser-android-universal-debug.apk"]=11.7 # Fallback for debug
REF_SIZES["renbrowser-ios.ipa"]=12.91
REF_SIZES["renbrowser-linux-amd64"]=36.29
REF_SIZES["renbrowser-linux-amd64.AppImage"]=93.58
REF_SIZES["renbrowser-linux-amd64.deb"]=14.01
REF_SIZES["renbrowser-linux-amd64.flatpak"]=10.24
REF_SIZES["renbrowser-linux-amd64.pkg.tar.zst"]=13.75
REF_SIZES["renbrowser-linux-amd64.rpm"]=14.18
REF_SIZES["renbrowser-linux-arm64"]=34.61
REF_SIZES["renbrowser-linux-arm64.AppImage"]=85.39
REF_SIZES["renbrowser-linux-arm64.deb"]=13.06
REF_SIZES["renbrowser-linux-arm64.pkg.tar.zst"]=12.70
REF_SIZES["renbrowser-linux-arm64.rpm"]=13.20
REF_SIZES["renbrowser-macos-universal.zip"]=26.86
REF_SIZES["renbrowser-micron-translator-backend.wasm"]=2.80
REF_SIZES["renbrowser-micron-translator.wasm"]=2.81
REF_SIZES["renbrowser-server-freebsd-amd64"]=34.88
REF_SIZES["renbrowser-server-freebsd-arm64"]=33.31
REF_SIZES["renbrowser-server-linux-amd64"]=35.77
REF_SIZES["renbrowser-server-linux-arm64"]=34.18
REF_SIZES["renbrowser-server-linux-armv6"]=33.56
REF_SIZES["renbrowser-server-netbsd-amd64"]=34.77
REF_SIZES["renbrowser-server-openbsd-amd64"]=34.85
REF_SIZES["renbrowser-server-windows-amd64.exe"]=35.91
REF_SIZES["renbrowser-server-windows7-amd64.exe"]=35.91
REF_SIZES["renbrowser-windows-amd64-installer.exe"]=15.06
REF_SIZES["renbrowser-windows-amd64.exe"]=36.43
REF_SIZES["renbrowser-windows-amd64-portable.zip"]=36.50

# Baselines are the 0.6.3 release build sizes (Go 1.27.5, TinyGo 0.45.0).
# Keep a 15% ceiling so large regressions fail.
THRESHOLD_RATIO=1.15

FAILED=0
DIRECTORY=${1:-release}

echo "Checking binary sizes in $DIRECTORY..."

for file in "$DIRECTORY"/*; do
    filename=$(basename "$file")
    
    # Skip checksums and SBOMs
    if [[ "$filename" == "SHA256SUMS.txt" || "$filename" == *"sbom"* ]]; then
        continue
    fi

    # Find matching reference
    ref_size=""
    for ref_name in "${!REF_SIZES[@]}"; do
        if [[ "$filename" == "$ref_name" ]]; then
            ref_size=${REF_SIZES[$ref_name]}
            break
        fi
    done

    if [ -n "$ref_size" ]; then
        size_bytes=$(stat -c%s "$file")
        size_mb=$(echo "scale=2; $size_bytes / 1048576" | bc)
        
        limit=$(echo "scale=2; $ref_size * $THRESHOLD_RATIO" | bc)
        
        echo -n "  $filename: $size_mb MB (ref: $ref_size MB, limit: $limit MB) "
        
        if (( $(echo "$size_mb > $limit" | bc -l) )); then
            echo "FAILED"
            FAILED=1
        else
            echo "OK"
        fi
    else
        echo "  $filename: No reference size found, skipping check."
    fi
done

if [ $FAILED -ne 0 ]; then
    echo "Error: One or more binaries have increased in size significantly!"
    exit 1
fi

echo "All binary sizes are within limits."
