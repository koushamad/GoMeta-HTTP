#!/bin/bash

echo "Building GoMeta..."
cd /Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP
go build -o bin/gometa .

if [ $? -eq 0 ]; then
    echo "✓ Build successful!"
    ls -lh bin/gometa
else
    echo "✗ Build failed"
    exit 1
fi
