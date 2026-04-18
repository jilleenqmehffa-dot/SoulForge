#!/bin/bash
# Setup script for SoulForge development environment

set -e  # Exit immediately if a command exits with a non-zero status

echo "Setting up SoulForge development environment..."

# Check if Go is installed
if ! command -v go &> /dev/null
then
    echo "Go is not installed. Please install Go 1.21+ before proceeding."
    exit 1
fi

# Check Go version
GO_VERSION=$(go version | cut -d ' ' -f 3 | cut -c 3-)
MIN_VERSION="1.21"
if [[ "$(printf '%s\n' "$MIN_VERSION" "$GO_VERSION" | sort -V | head -n1)" != "$MIN_VERSION" ]]; then
    echo "Go version $GO_VERSION is less than required $MIN_VERSION"
    exit 1
fi

echo "Go version $GO_VERSION is compatible."

# Install Go dependencies
echo "Installing Go dependencies..."
go mod tidy

# Create necessary directories
echo "Creating data directories..."
mkdir -p data logs

# Check if Docker is installed
if command -v docker &> /dev/null && command -v docker-compose &> /dev/null
then
    echo "Docker and Docker Compose are available. Setting up services..."
    
    # Start MQTT and InfluxDB services
    cd docker/
    docker-compose up -d mqtt-broker influxdb
    cd ..
    
    echo "Waiting for services to start..."
    sleep 10
    
    # Check if services are running
    if docker-compose -f docker/docker-compose.yml ps | grep -q "Up"; then
        echo "Services started successfully."
    else
        echo "Warning: Could not confirm services are running. Please check manually."
    fi
else
    echo "Docker or Docker Compose not found. Skipping service setup."
fi

echo "Development environment setup complete."
echo ""
echo "To run the application in development mode:"
echo "  go run src/main.go"
echo ""
echo "To build the application:"
echo "  go build -o bin/soulforge src/main.go"
echo ""
echo "To run with Docker:"
echo "  cd docker && docker-compose up --build"