#!/bin/bash

# Script untuk generate Gmail OAuth2 token
# Usage: ./scripts/generate-gmail-token.sh

set -e

echo "🔧 Gmail Token Generator"
echo "========================"

# Check if credentials.json exists
if [ ! -f "credentials.json" ]; then
    echo "❌ credentials.json tidak ditemukan!"
    echo "📝 Pastikan Anda memiliki credentials.json dari Google Cloud Console"
    echo "📖 Panduan: https://developers.google.com/gmail/api/quickstart/go"
    exit 1
fi

echo "✅ credentials.json ditemukan"

# Build the token generator
echo "🔨 Building Gmail token generator..."
go build -o bin/gmail-token-generator ./cmd/gmail-token-generator

# Run the token generator
echo "🚀 Starting token generation..."
echo "📝 Follow the instructions in your browser"
echo ""

# Create gmail directory if it doesn't exist
mkdir -p gmail

# Run the generator
./bin/gmail-token-generator

# Check if token was generated
if [ -f "gmail/token.json" ]; then
    echo ""
    echo "✅ Token berhasil dibuat: gmail/token.json"
    echo ""
    echo "🐳 Untuk menggunakan di Docker, copy token ini:"
    echo "-------------------------------------------"
    cat gmail/token.json | base64 | tr -d '\n'
    echo ""
    echo "-------------------------------------------"
    echo ""
    echo "📋 Atau set environment variable:"
    echo "export GMAIL_TOKEN_JSON='$(cat gmail/token.json)'"
    echo ""
    echo "🐳 Untuk Docker Compose, tambahkan di .env:"
    echo "GMAIL_TOKEN_JSON=$(cat gmail/token.json | base64 | tr -d '\n')"
else
    echo "❌ Token gagal dibuat!"
    exit 1
fi
