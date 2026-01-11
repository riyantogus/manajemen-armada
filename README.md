# Sistem Manajemen Armada

Untuk mendemokan sistem, terdiri dari:

- Golang untuk pengembangan layanan backend
- MQTT (Eclipse Mosquitto) untuk menerima data lokasi kendaraan
- PostgreSQL untuk menyimpan data lokasi kendaraan
- RabbitMQ untuk memproses event berbasis geofence

Semua komponen dipackage dengan docker compose

## Menjalankan Semua Service

Step 1: Jalankan docker compose

```bash
docker-compose up -d
```

Step 2: Jalankan Publikasi Data MQTT

```bash
go run cmd/mqtt-simulator/main.go
```

Step 3: Jalankan RabbitMQ Worker

```bash
go run cmd/rabbitmq-worker/main.go
```

Step 4: Verifikasi Dashboard RabbitMQ

- username: guest
- password: guest

```bash
http://localhost:15672
```

Step 5: Tes API dengan Postman

Import Collection & Environment:

- Import collection: docs/postman/Manajemen_Armada_API.postman_collection.json
- Import environment: docs/postman/Manajemen_Armada_Dev.postman_environment.json

```bash
http://localhost:8080
```
