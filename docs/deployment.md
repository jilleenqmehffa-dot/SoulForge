# Deployment Guide

This guide covers different methods to deploy SoulForge Digital Twin Engine in various environments.

## Docker Compose Deployment (Recommended)

### Prerequisites
- Docker Engine >= 20.10
- Docker Compose plugin

### Deployment Steps

1. Clone or download the repository:
```bash
git clone https://github.com/jilleenqmehffa-dot/SoulForge
cd SoulForge
```

2. Navigate to the docker directory:
```bash
cd docker
```

3. Adjust configuration in the `docker-compose.yml` or `src/config/app_config.yaml`:
   - Change default passwords and tokens
   - Update MQTT broker settings if needed
   - Set proper InfluxDB credentials

4. Start all services:
```bash
docker-compose up -d
```

5. Verify all services are running:
```bash
docker-compose ps
```

6. Access the web interface:
   - Open http://localhost in your browser
   - The API will be accessible at http://localhost/api/v1

### Persistent Data

Docker volumes are used to preserve data between container recreations:
- `mqtt_data`: Stores MQTT broker data
- `influx_data`: Stores time-series data in InfluxDB
- `app_data`: Stores application state

## Production Considerations

### Security

- Change all default passwords
- Enable SSL/TLS for all communications
- Use private networks for internal service communication
- Regular backups
- Monitor services logs

### Performance

- Monitor resource usage and scale as needed
- Configure appropriate retention policies in InfluxDB
- Consider horizontal scaling for larger deployments

## Configuration Updates

### Updating Configuration

1. Stop the running services:
```bash
docker-compose down
```

2. Modify the `docker-compose.yml` or the configuration files in src/config/

3. Start the services again:
```bash
docker-compose up -d
```

## Backups

Regular backups should be performed for:

1. SQLite database (`./data/app.db`)
2. InfluxDB data
3. Configuration files
4. Custom visualizations or rules

A backup script is available in `tools/scripts/backup.sh`.

## Troubleshooting

Common issues and solutions:

- Service failing to start: Check logs with `docker-compose logs [service-name]`
- Connection timeouts: Verify network connectivity between services
- High resource usage: Check InfluxDB retention policies and data volume
- Authentication issues: Verify tokens and credentials in configuration files