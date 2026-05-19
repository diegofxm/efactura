#!/bin/bash

echo "========================================"
echo "  E-Factura - Electronic Invoice Manager"
echo "========================================"
echo ""

# Create data directory if it doesn't exist
if [ ! -d "$(dirname "$0")/core/data" ]; then
    echo "Setting up E-Factura for first time..."
    mkdir -p "$(dirname "$0")/core/data"
    echo "Setup complete!"
    echo ""
fi

echo "Starting server..."
echo ""

cd "$(dirname "$0")/core"

# Open browser (works on Linux and Mac)
if [[ "$OSTYPE" == "linux-gnu"* ]]; then
    xdg-open "http://127.0.0.1:3000" &
elif [[ "$OSTYPE" == "darwin"* ]]; then
    open "http://127.0.0.1:3000" &
fi

./efactura
