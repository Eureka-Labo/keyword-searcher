#!/bin/bash
set -e

# Install Playwright Go driver if not already installed
if [ ! -f "/root/.cache/ms-playwright-go/1.52.0/package/cli.js" ]; then
    echo "Downloading Playwright Go driver..."
    mkdir -p /root/.cache/ms-playwright-go/1.52.0
    (
        cd /root/.cache/ms-playwright-go/1.52.0
        
        # Download the driver from Microsoft CDN
        curl -L -o driver.zip "https://playwright.azureedge.net/builds/driver/playwright-1.52.0-linux-arm64.zip"
        unzip -q driver.zip
        rm driver.zip
    )
    echo "Playwright driver installed successfully"
fi

# Run the worker
exec "$@"
