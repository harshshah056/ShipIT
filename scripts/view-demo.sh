#!/bin/bash

# Run the demo
echo "Running ShipIt Demo..."
echo ""
./shipit-demo

echo ""
echo "════════════════════════════════════════════════════════════════"
echo "📄 Generated Dockerfiles - Full Content"
echo "════════════════════════════════════════════════════════════════"
echo ""

# View all generated Dockerfiles
for dir in /tmp/shipit-demo/*/; do
    if [ -f "$dir/Dockerfile" ]; then
        dirname=$(basename "$dir")
        echo "┌─────────────────────────────────────────────────────────────┐"
        echo "│ $dirname/Dockerfile"
        echo "└─────────────────────────────────────────────────────────────┘"
        cat "$dir/Dockerfile"
        echo ""
    fi
done

echo "════════════════════════════════════════════════════════════════"
echo "✅ All Dockerfiles generated successfully!"
echo "════════════════════════════════════════════════════════════════"

