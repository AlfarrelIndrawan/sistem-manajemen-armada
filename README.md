# 🚀 Sistem Manajemen Armada (Event-Driven Microservices)

Project ini adalah simulasi sistem manajemen armada berbasis **event-driven architecture** menggunakan:

* MQTT (data ingestion)
* Golang (services)
* PostgreSQL (storage)
* RabbitMQ (message broker)
* Docker Compose (orchestration)

---

# 🧠 Arsitektur Sistem

```
MQTT → Ingest Service → PostgreSQL → API Service 
                      → RabbitMQ → Worker Service
```
![simpler arsitektur](image.png)

### Penjelasan:

1. **MQTT Publisher** mengirim data kendaraan (mock)
2. **Ingest Service**:

   * subscribe ke MQTT
   * simpan data ke PostgreSQL
   * kirimkan data ke RabbitMQ **jika** kendaraan masuk ke radius 50 meter dari titik yang ditentukan
3. **API Service**:

   * menyediakan endpoint GET data lokasi kendaraan
4. **Worker Service**:

   * consume event dari RabbitMQ
   * memproses event (logging)

---

# 📁 Struktur Project

```
.
├── docker-compose.yml
├── migrations
├── mosquitto
├── scripts/mqtt_publisher
├── services
│   ├── api
│   ├── ingest
│   └── worker
└── shared
```

---

# ⚙️ Prerequisites

Pastikan sudah terinstall:

* Docker
* Docker Compose
* Go (optional, untuk development lokal)

---

# 🐳 Cara Menjalankan (Full Docker)

## 1. Clone Repository

```
git clone <repo-url>
cd sistem-manajemen-armada
```

---

## 2. Jalankan Semua Service

```
docker compose up --build
```

## 3. Jalankan Migration

```
docker compose up migrate
```

---

## 4. Pastikan Semua Service Running

```
docker ps
```

Service yang harus muncul:

* postgres
* mqtt
* rabbitmq
* ingest
* api
* worker

---

# 🧪 Testing End-to-End

## 1. Publish Data ke MQTT

```
go run ./scripts/mqtt_publisher/main.go
```

---

## 2. Monitor Ingest Service

```
docker logs -f ingest
```

Pastikan data diterima dan masuk ke database.

---

## 3. Monitor Worker (RabbitMQ Consumer)

```
docker logs -f worker
```

Expected output:

```
Received event: vehicle inside radius: B1
```

---

## 4. Verifikasi Data di PostgreSQL

```
docker exec -it postgres psql -U postgres -d vehicles
```

Lalu jalankan:

```
SELECT * FROM vehicle_locations;
```

---

# 🗄️ Database

## Akses PostgreSQL

```
psql -h localhost -U postgres -d vehicles
```

Password:

```
postgres
```

## Query Data

```
SELECT * FROM vehicle_locations;
```

---

# 🐇 RabbitMQ UI

Akses:

```
http://localhost:15672
```

Login:

```
guest / guest
```

---

# 🔌 API Endpoint

## Get All Location of a Vehicle with unix timestamp filter

```
GET http://localhost:8080/vehicles/:vehicle_id/history?start=1775200105&end=1775200109
```

---

## Get Last Location of a Vehicle

```
GET http://localhost:8080/vehicles/:vehicle_id/location
```

---

# ⚠️ Catatan Penting

* Semua service menggunakan **Docker network internal**
* Gunakan hostname:

  * `postgres`
  * `mqtt`
  * `rabbitmq`
* Jangan gunakan IP container
* Sudah ada retry mechanism untuk handle service startup delay
