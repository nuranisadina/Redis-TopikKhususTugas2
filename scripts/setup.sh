#!/bin/bash
# scripts/setup.sh — Quick setup for local development

echo "=== Redis Method Tracker - Setup Script ==="

# Copy environment file
if [ ! -f .env ]; then
    cp .env.example .env
    echo "✅ Created .env from .env.example"
else
    echo "ℹ️  .env already exists, skipping"
fi

# Download Go dependencies
echo "📦 Downloading Go dependencies..."
go mod tidy

echo ""
echo "=== Setup Complete ==="
echo "Make sure Redis is running on localhost:6379"
echo "Then run: make run"
