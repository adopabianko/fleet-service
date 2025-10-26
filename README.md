# 🚍 Sistem Manajemen Armada (Fleet Management System)

Sistem ini merupakan backend sederhana untuk manajemen armada kendaraan berbasis event-driven architecture.
Aplikasi menerima data lokasi kendaraan melalui MQTT, menyimpannya ke PostgreSQL,
dan mengirimkan event geofence ke RabbitMQ ketika kendaraan memasuki area radius 50 meter dari titik tertentu.

## ⚙️ Teknologi yang Digunakan
| Komponen            | Teknologi         | Deskripsi                                                            |
| ------------------- | ----------------- | -------------------------------------------------------------------- |
| **Backend Service** | Go + Gin          | API utama untuk menerima data dari MQTT dan memproses event geofence |
| **Database**        | PostgreSQL        | Penyimpanan histori lokasi kendaraan                                 |
| **Message Broker**  | RabbitMQ          | Menangani event `geofence_entry`                                     |
| **MQTT Broker**     | Eclipse Mosquitto | Jalur komunikasi antara kendaraan dan backend                        |
| **pgAdmin**         | dpage/pgadmin4    | Antarmuka visual untuk PostgreSQL                                    |
| **Docker Compose**  | Docker            | Orkestrasi seluruh komponen sistem                                   |

## 🧱 Arsitektur Singkat
```scss
Publisher (Kendaraan) → MQTT Broker (Mosquitto)
            ↓
       Backend Service (Go)
            ↓
   ├── Simpan ke PostgreSQL
   └── Jika masuk geofence → Publish ke RabbitMQ
```

## 📦 Struktur Folder
```csharp
.
├── service/
│   ├── cmd/                # Entry point aplikasi
│   ├── internal/           # Clean architecture modules
│   │   ├── domain/
│   │   ├── usecase/
│   │   ├── infrastructure/
│   │   └── service/
│   ├── pkg/                # Utility (db, logger, etc)
│   ├── init.sql            # Inisialisasi database
│   ├── docker-compose.yml  # Orkestrasi container utama
│   └── ...
├── worker/
│   └── main.go             # Worker event consumer
└── Fleet Service.postman_collection.json
```

# 🧩 Arsitektur Sistem
```lua
+-----------------------+
|  Publisher Mock (Go)  |
|  /fleet/vehicle/...   |
+----------+------------+
           |
           | MQTT Publish
           v
+-----------------------+
|  Mosquitto (MQTT)     |
+----------+------------+
           |
           | MQTT Subscribe
           v
+-----------------------------+
| Backend Service (Go)        |
|  - Simpan lokasi ke DB      |
|  - Deteksi geofence (50m)   |
|  - Publish event ke RabbitMQ|
+----------+------------------+
           |
   +-------+-------+
   |               |
   v               v
+---------+   +-------------+
|Postgres |   | RabbitMQ    |
|fleetdb  |   | geofence_evt|
+----+----+   +------+------+ 
     |                |
     |                v
     |         +-------------+
     |         |   Worker    |
     |         +-------------+
     |
     v
+-------------+
|   pgAdmin   |
+-------------+
```

## 🚀 Menjalankan Sistem
## 1️⃣ Clone Repository

```bash
git clone https://github.com/adopabianko/fleet-service.git
cd fleet-service
```

## 2️⃣ Jalankan Semua Service
Pastikan Docker sudah terinstal di sistem kamu.
```bash
cd service
docker compose up --build
```

Setelah semua container berjalan, akses melalui:
| Komponen               | URL                                              | Deskripsi              |
| ---------------------- | ------------------------------------------------ | ---------------------- |
| **Backend API**        | [http://localhost:8080](http://localhost:8080)   | Endpoint utama         |
| **RabbitMQ Dashboard** | [http://localhost:15672](http://localhost:15672) | Dashboard event queue  |
| **pgAdmin 4**          | [http://localhost:5050](http://localhost:5050)   | UI database PostgreSQL |

## 3️⃣ Import Koleksi Postman
Import file berikut ke Postman untuk mencoba API:
```bash
cd worker
go run main.go
```

## 🔑 Kredensial Default
| Komponen                 | URL / Host                                            | Username          | Password    |
| ------------------------ | ----------------------------------------------------- | ----------------- | ----------- |
| **Backend API**          | [http://localhost:8080](http://localhost:8080)        | —                 | —           |
| **RabbitMQ**             | [http://localhost:15672](http://localhost:15672)      | `guest`           | `guest`     |
| **pgAdmin**              | [http://localhost:5050](http://localhost:5050)        | `admin@fleet.com` | `admin123`  |
| **FleetDB (PostgreSQL)** | Host: `postgres` <br> Port: `5432` <br> DB: `fleetdb` | `fleet`           | `fleetpass` |

## 🧭 Endpoint Utama
| Endpoint                                        | Method | Deskripsi                                              |
| ----------------------------------------------- | ------ | ------------------------------------------------------ |
| `/health`                                       | `GET`  | Mengecek status service                                |
| `/vehicles/:id/location`                        | `GET`  | Mendapatkan lokasi terakhir kendaraan                  |
| `/vehicles/:id/history?start={start}&end={end}` | `GET`  | Mendapatkan histori lokasi kendaraan berdasarkan waktu |