# Backend Golang – Gin + GORM + Basic Auth

Backend REST API menggunakan **Golang**, **Gin**, **GORM**, **Basic Authentication**, dan **Air** untuk live reload.
Project ini menggunakan pola **Repository → Service → Controller → Route → DTO** agar mudah di-maintain dan scalable.

---

## 🚀 Cara Menjalankan Aplikasi (Menggunakan Air)

### 1. Install Air
```bash
go install github.com/air-verse/air@latest
```

Pastikan `$GOPATH/bin` sudah ada di `PATH`.

Cek:
```bash
air -v
```

---

### 2. Jalankan Aplikasi
```bash
air
```

Aplikasi akan berjalan di:
```
http://localhost:8080
```

Setiap perubahan file `.go` akan otomatis me-restart aplikasi.

---

## ⚙️ Setup Database di Environment Variable

Buat file `.env` di root project (copy dari `.env-example`):

```env
# App
APP_PORT=8080

# Database
DB_POSTGRES_DSN=postgres://username:password@localhost:5432/dbname?sslmode=disable
DB_REDSHIFT_DSN=postgres://username:password@localhost:5432/dbname?sslmode=disable

# Basic Auth
BASIC_AUTH_USERNAME=admin
BASIC_AUTH_PASSWORD=secret
```

---

## 🔐 Setup Basic Authentication

Basic Auth digunakan sebagai middleware.

Environment yang wajib ada:
```env
BASIC_AUTH_USERNAME=admin
BASIC_AUTH_PASSWORD=secret
```

Contoh request:
```bash
curl -u admin:secret http://localhost:8080/api/v1/sample/sample-ok
```

---

## 📦 Cara Menggunakan Response Helper

### Response Success
```go
response.OK(c, data)
response.OK(c, data, "Custom message")
```

Response:
```json
{
  "status": true,
  "message": "Success",
  "data": {}
}
```

---

### Response Fail
```go
response.Fail(c, "Error message", 400)
```

Response:
```json
{
  "status": false,
  "message": "Error message",
  "data": null
}
```

---

## 🧱 Tahapan Membuat Entitas Baru

### 1. Repository
- Bertugas mengakses database
- Tidak boleh ada logic bisnis

### 2. Service
- Menangani business logic
- Memanggil repository

### 3. Controller
- Validasi request
- Mapping DTO → Model
- Mengembalikan response

### 4. Routing
- Mapping endpoint ke controller
- Mengatur middleware

### 5. DTO
- Validasi payload
- Membatasi field request
- Memisahkan request dengan model database

---

## 📖 Swagger

Swagger dapat diakses di:
```
http://localhost:8080/swagger/index.html
```

Generate ulang swagger:
```bash
swag init
```

---

## 🧠 Arsitektur Singkat

```
Request
 → Middleware
 → Route
 → Controller
 → Service
 → Repository
 → Database
```
