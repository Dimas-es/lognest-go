# Panduan Integrasi LogNest Go SDK

LogNest Go SDK adalah library structured logging yang aman, asinkron (non-blocking), dan memiliki fitur *auto-instrumentation* pintar.

---

## 📦 1. Instalasi & Pengaturan

Pertama, tambahkan SDK ke dalam project Go Anda:
```bash
go get github.com/Dimas-es/lognest-go
```

Tambahkan pengaturan berikut ke file `.env` Anda atau *environment variables* di server:
```env
LOGNEST_API_URL=http://<IP_Atau_Domain_LogNest>:8000
LOGNEST_API_KEY=LGN-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
```

Inisialisasi klien di awal aplikasi Anda (contohnya di `main.go`):
```go
package main

import "github.com/Dimas-es/lognest-go"

func main() {
	// 1. Inisialisasi client super gampang yang otomatis membaca .env
	client := lognest.NewDefaultClient()
	
	// Pastikan flush semua log sebelum aplikasi berhenti
	defer client.Close()
	
	// (Selanjutnya: Pasang middleware atau gunakan log manual di bawah)
}
```

---

## ⚡ 2. Auto-Instrumentation (HTTP Middleware)

Anda dapat secara otomatis mencatat seluruh HTTP request (method, url, durasi, status, ip). SDK ini bersifat *framework-agnostic*. 

### Menggunakan `net/http` bawaan
```go
import "net/http"

// ... di dalam main()
mux := http.NewServeMux()
mux.HandleFunc("/api/hello", func(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte(`{"status":"ok"}`))
})

// Bungkus mux Anda dengan Middleware LogNest
handler := lognest.HTTPMiddleware(client)(mux)
http.ListenAndServe(":8080", handler)
```

*(Untuk framework lain seperti Gin, Fiber, atau Echo, Anda cukup meneruskan data path/method ke `client.LogHTTP(details)` di dalam middleware buatan sendiri)*

---

## 📝 3. Penggunaan Manual (`lognest.Client`)

Gunakan klien yang sudah diinisialisasi untuk mencatat event dan audit manual:

```go
// Logging standar
client.Info("User created successfully", map[string]interface{}{"userId": "123"})
client.Warning("Resource usage is high", map[string]interface{}{"cpu": 85})
client.Error("Failed to connect to database", nil)

// Logging Audit (Untuk mencatat aktivitas CRUD)
client.Audit(lognest.AuditLogRequest{
	Action:     "CREATE",
	Resource:   "Ticket",
	ResourceID: "TKT-90812",
	PerformedBy: map[string]interface{}{
		"id":   "user-456",
		"name": "Jane Doe",
	},
	StatusCode: 201,
})

// Log Sesi Aplikasi
client.StartSession("Service user-service dinyalakan", nil)
```

---

## 🎯 Info Penting

- **Deduplikasi Otomatis**: SDK menyaring log yang identik yang dikirim berulang kali (spam) dalam waktu kurang dari 1 detik.
- **Path Sanitization**: Parameter dinamis akan otomatis disembunyikan untuk menjaga statistik tetap bersih (contoh: `/api/users/9b1deb4d` menjadi `/api/users/:id`).
- **Asinkron**: SDK bekerja di *background worker*, jadi log tidak akan memperlambat response HTTP dari aplikasi Anda.
