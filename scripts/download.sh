#!/bin/sh
# Download the publisher's XML exports into data/.
# Equivalent to: go run ./cmd/nyccode fetch
set -e
cd "$(dirname "$0")/.."
mkdir -p data
curl -fsSL -o data/Charter_XML.zip https://files.amlegal.com/pdffiles/NewYorkCity/Charter/XML.zip
curl -fsSL -o data/Admin_XML.zip https://files.amlegal.com/pdffiles/NewYorkCity/Admin/XML.zip
curl -fsSL -o data/Rules_XML.zip https://files.amlegal.com/pdffiles/NewYorkCity/Rules/XML.zip
