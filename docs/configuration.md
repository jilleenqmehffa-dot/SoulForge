# Configuration Guide

This document explains how to configure the SoulForge Digital Twin Engine for your environment.

## Main Configuration File

The primary configuration file is `src/config/app_config.yaml`. Copy the example file `app_config.yaml` to `src/config/app_config.yaml` and adjust settings according to your needs.

## Configuration Options

### Server Settings

- `server.port`: Port on which the application will listen
- `server.host`: Host on which the application will bind
- `server.read_timeout`: Maximum duration for reading the entire request, including the body
- `server.write_timeout`: Maximum duration before timing out writes of the response
- `server.cors`: Cross-Origin Resource Sharing settings

### MQTT Settings

- `mqtt.broker_url`: URL of the MQTT broker (e.g., tcp://localhost:1883)
- `mqtt.client_id`: Unique client ID for this application instance
- `mqtt.username`, `mqtt.password`: Authentication credentials (if required)
- `mqtt.qos`: Quality of Service level for MQTT messages (0, 1, or 2)
- `mqtt.retained`: Whether MQTT messages should be retained
- `mqtt.connection_retries`: Number of attempts to reconnect to the broker

### InfluxDB Settings

- `influxdb.url`: URL of the InfluxDB instance
- `influxdb.token`: Auth token for InfluxDB 2.x
- `influxdb.org`: Organization name in InfluxDB
- `influxdb.bucket`: Bucket name for storing data
- `influxdb.timeout`: Request timeout in seconds

### Database

- `database.path`: Path to the SQLite database file

### Security Settings

- `security.jwt_secret`: Secret key used for signing JWT tokens
- `security.api_key_length`: Length of generated API keys
- `security.session_ttl`: Session time-to-live in minutes
- `security.password_salt`: Salt used for password hashing

## Environment Variables

Some configuration may also be overridden through environment variables, but the YAML file is preferred for personal deployments.