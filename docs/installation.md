# Installation Guide

This guide will walk you through installing and setting up the SoulForge Digital Twin Engine on your personal machine.

## Prerequisites

Before starting the installation, please ensure you have the following software installed:

- Docker and Docker Compose (recommended approach)
- Go 1.21+ (if building from source)
- Git

For hardware requirements, ensure you have:
- At least 2GB RAM (4GB+ recommended)
- At least 5GB free disk space
- Network access for downloading dependencies

## Quick Start with Docker (Recommended)

For the quickest deployment, we recommend using Docker Compose:

1. Clone the repository:
```bash
git clone https://github.com/jilleenqmehffa-dot/SoulForge
cd SoulForge
```

2. Navigate to the docker directory:
```bash
cd docker
```

3. Start the services:
```bash
docker-compose up -d
```

4. Access your SoulForge instance at http://localhost

## Manual Installation

If you prefer to run the application without containers:

Coming soon - detailed manual installation instructions.

## Configuration

After installation, you can customize your configuration by editing the `config/app_config.yaml` file. See [configuration documentation](configuration.md) for details.

## Next Steps

Once installed, visit the [getting started guide](../README.md) to learn how to connect your first device and start collecting data.