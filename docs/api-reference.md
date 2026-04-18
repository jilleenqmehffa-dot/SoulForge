# API Reference

This document details the APIs available in SoulForge Digital Twin Engine.

## Base URL

All API endpoints are prefixed with `/api/v1/`.

## Authentication

Most endpoints require authentication. Two methods are supported:

- JWT Token: Send in Authorization header as `Bearer {token}`
- API Key: For device authentication, send in X-API-KEY header

## Common Response Format

Successful responses follow this format:

```json
{
  "success": true,
  "data": {},
  "message": "Operation successful"
}
```

Error responses follow this format:

```json
{
  "success": false,
  "error": {
    "code": "ERROR_CODE",
    "message": "Human readable error message"
  }
}
```

## Endpoints

### GET /devices

Retrieve a list of all registered devices.

#### Query Parameters
- limit: Number of records to return (default: 50)
- offset: Offset for pagination (default: 0)
- sortBy: Field to sort by (default: createdAt)
- order: Sort order ascending(desc) or descending(asc) (default: desc)

#### Example Request

```bash
curl -H "Authorization: Bearer {jwt_token}" \
  http://localhost/api/v1/devices
```

#### Example Response

```json
{
  "success": true,
  "data": [
    {
      "id": "dev_123456",
      "name": "Temperature Sensor 1",
      "type": "temperature",
      "status": "online",
      "lastSeen": "2024-01-15T12:00:00Z",
      "location": "Building A, Room 101",
      "createdAt": "2024-01-10T08:00:00Z"
    }
  ],
  "message": "Devices retrieved successfully"
}
```

### POST /devices/register

Register a new device in the system.

#### Headers
- Content-Type: application/json

#### Request Body
- name: Device name
- type: Device type (e.g., sensor, actuator)
- model: Device model identifier
- serialNumber: Device serial number
- location: Physical location of the device
- capabilities: Array of capabilities the device supports

#### Example Request

```bash
curl -X POST \
  -H "Authorization: Bearer {jwt_token}" \
  -H "Content-Type: application/json" \
  -d '{"name":"New Temperature Sensor","type":"temperature","model":"TMP36","serialNumber":"SN-12345","location":"Room 201"}' \
  http://localhost/api/v1/devices/register
```

#### Example Response

```json
{
  "success": true,
  "data": {
    "device": {
      "id": "dev_789012",
      "name": "New Temperature Sensor",
      "apiKey": "generated-api-key-here",
      "registeredAt": "2024-01-15T10:30:00Z"
    }
  },
  "message": "Device registered successfully"
}
```

### GET /devices/{id}/status

Get the status of a specific device.

#### Path Parameters
- id: Device ID

#### Example Request

```bash
curl -H "Authorization: Bearer {jwt_token}" \
  http://localhost/api/v1/devices/dev_123456/status
```

### GET /dashboard/data

Get dashboard data for visualization.

#### Query Parameters
- from: Start time for data range (ISO 8601 format)
- to: End time for data range (ISO 8601 format)
- metric: Specific metric to retrieve (optional)

#### Example Request

```bash
curl -H "Authorization: Bearer {jwt_token}" \
  "http://localhost/api/v1/dashboard/data?from=2024-01-14T00:00:00Z&to=2024-01-15T00:00:00Z"
```

#### Example Response

```json
{
  "success": true,
  "data": {
    "timeSeries": [
      {
        "metric": "temperature",
        "deviceId": "dev_123456",
        "dataset": [
          {"timestamp": "2024-01-14T10:00:00Z", "value": 23.5},
          {"timestamp": "2024-01-14T11:00:00Z", "value": 24.1}
        ]
      }
    ],
    "summary": {
      "averageTemp": 23.8,
      "minTemp": 22.0,
      "maxTemp": 25.6,
      "totalDataPoints": 144
    }
  },
  "message": "Dashboard data retrieved successfully"
}
```

## Error Codes

| Code | Description |
|------|-------------|
| AUTH_001 | Invalid or missing authentication |
| AUTH_002 | Expired token |
| DEVICE_001 | Device not found |
| DEVICE_002 | Device already registered |
| DATA_001 | Data not available |
| VALIDATION_001 | Invalid request parameters |
| SERVER_001 | Internal server error |