# Apps Web KKI
### Sistem Authentication – Fullstack Developer Assessment

Aplikasi web authentication untuk kebutuhan internal tim kecil yang dikembangkan sebagai bagian dari **Asesmen Keterampilan Fullstack Developer PT Kuliner Kreasindo Inovasi (Divisi Future Technology and Innovation / FTI)**.

Aplikasi ini dibangun menggunakan Golang sebagai backend, PostgreSQL sebagai database, serta HTML, CSS, dan JavaScript untuk frontend. Seluruh layanan dijalankan menggunakan Docker Compose.

---

## 📋 Features

### Fitur Utama

- **User Registration** – Registrasi menggunakan email, username, dan password.
- **User Login** – Login menggunakan email atau username.
- **User Logout** – Mengakhiri sesi autentikasi.
- **User Profile** – Menampilkan informasi profil pengguna setelah login.
- **Role-Based Access Control** – Dua jenis role: `user` dan `admin`.
- **Admin User Management** – Admin dapat melihat daftar seluruh pengguna.
- **Automatic Admin Seeding** – Pembuatan akun admin pertama secara otomatis.
- **Session Limitation** – Maksimal dua sesi aktif untuk setiap akun.
- **Automatic Session Replacement** – Login ketiga menghapus sesi terlama.
- **Force Logout** – Admin dapat mengakhiri seluruh sesi aktif pengguna lain.

### Fitur Tambahan

- Validasi format email, username, dan panjang password.
- Informasi jumlah sesi aktif pada halaman admin.
- Informasi jumlah sesi aktif pada halaman profil.
- Email dan username tidak membedakan huruf besar dan kecil.
- Respons login diseragamkan untuk mengurangi kebocoran informasi akun.
- Endpoint `/healthz` untuk memeriksa status aplikasi.
- Health check PostgreSQL melalui Docker Compose.

---

## 🛠️ Tech Stack

| Technology | Description |
|---|---|
| Go (Golang) | Backend Development |
| PostgreSQL | Relational Database |
| HTML5 | Frontend Structure |
| CSS3 | Frontend Styling |
| JavaScript | Frontend Interaction |
| Docker | Containerization |
| Docker Compose | Application Deployment |
| Nginx | Web Server & Reverse Proxy |
| pgx | PostgreSQL Driver |
| bcrypt | Password Hashing |
| GitHub Copilot | AI Coding Assistant |

---

## 📁 Project Structure

```text
Apps-Web-KKI/
│
├── backend/
│   ├── main.go
│   ├── config.go
│   ├── db.go
│   ├── store.go
│   ├── handlers.go
│   │
│   └── migrations/
│       └── ...
│
├── frontend/
│   ├── index.html
│   ├── app.js
│   ├── style.css
│   └── nginx.conf
│
├── docker-compose.yml
├── .env.example
└── README.md
```

### Backend

| File | Description |
|---|---|
| `main.go` | Routing, endpoint, dan startup aplikasi. |
| `config.go` | Konfigurasi environment variables. |
| `db.go` | Koneksi database, migrasi, dan admin seeding. |
| `store.go` | Query SQL, transaksi, dan session management. |
| `handlers.go` | HTTP handlers, authentication, dan middleware. |
| `migrations/` | Database schema dan SQL migrations. |

### Frontend

| File | Description |
|---|---|
| `index.html` | Struktur halaman aplikasi. |
| `app.js` | Interaksi dan integrasi REST API. |
| `style.css` | Tampilan dan styling aplikasi. |
| `nginx.conf` | Konfigurasi Nginx dan reverse proxy. |

---

## 🚀 Installation & Setup

### Requirements

Pastikan perangkat telah memiliki:

- Git
- Docker
- Docker Compose
- Docker Desktop (Windows)

### 1. Clone Repository

```bash
git clone <tautan-repositori-ini>
cd <nama-repositori>
```

### 2. Environment Configuration

Salin file `.env.example` menjadi `.env`.

```bash
cp .env.example .env
```

Sesuaikan konfigurasi environment apabila diperlukan.

### 3. Build & Run Application

```bash
docker compose up -d --build
```

Docker Compose akan menjalankan backend, frontend, dan database PostgreSQL.

Migrasi database serta pembuatan akun admin pertama dilakukan secara otomatis ketika backend dijalankan.

### 4. Access Application

| Service | URL |
|---|---|
| Frontend | http://localhost:3000 |
| Backend | http://localhost:8080 |
| Health Check | http://localhost:8080/healthz |

---

## 🔐 Default Admin Account

Akun administrator pertama dibuat secara otomatis berdasarkan konfigurasi environment pada `.env`.

Kredensial bawaan dari `.env.example`:

| Field | Value |
|---|---|
| Username | `admin` |
| Email | `admin@example.com` |
| Password | `Admin12345!` |
| Role | `admin` |

> **Security Notice:** Ganti kredensial bawaan sebelum aplikasi digunakan di lingkungan sebenarnya. Apabila akun dengan email atau username yang sama sudah tersedia, proses seeding tidak akan menimpa akun tersebut.

---

## 🌐 API Documentation

Daftar endpoint REST API yang tersedia:

| Method | Endpoint | Access | Description |
|---|---|---|---|
| POST | `/api/auth/register` | Public | Registrasi pengguna baru. |
| POST | `/api/auth/login` | Public | Login menggunakan email atau username. |
| POST | `/api/auth/logout` | Authenticated | Mengakhiri sesi saat ini. |
| GET | `/api/profile` | Authenticated | Mengambil informasi profil pengguna. |
| GET | `/api/admin/users` | Admin | Mengambil daftar seluruh pengguna. |
| POST | `/api/admin/users/{id}/force-logout` | Admin | Menghapus seluruh sesi pengguna tertentu. |
| GET | `/healthz` | Public | Memeriksa status aplikasi. |

### Example API Request

**Login**

```bash
curl -c jar.txt \
  -H 'Content-Type: application/json' \
  -d '{"identifier":"admin","password":"Admin12345!"}' \
  http://localhost:8080/api/auth/login
```

**Get All Users (Admin)**

```bash
curl -b jar.txt \
  http://localhost:8080/api/admin/users
```

File `jar.txt` digunakan untuk menyimpan cookie autentikasi setelah proses login berhasil.

---

## ⚙️ Technical Decisions

### 1. Golang sebagai Backend

Golang dipilih karena memiliki performa yang baik, mendukung concurrency, serta menyediakan standard library yang cukup untuk membangun REST API. Implementasi HTTP menggunakan `net/http` dengan routing bawaan Go 1.22.

### 2. PostgreSQL sebagai Database

PostgreSQL digunakan untuk menyimpan informasi pengguna, kredensial, role, dan sesi autentikasi. Interaksi database dilakukan menggunakan library `pgx`.

### 3. Server-Side Session, Bukan JWT

Sistem menggunakan server-side session yang disimpan di tabel `sessions`, bukan JWT stateless. Pendekatan ini dipilih karena pembatasan maksimal dua sesi aktif dan kebutuhan force logout memerlukan kemampuan pencabutan sesi secara langsung melalui database.

### 4. Authentication Token

Token sesi dibuat menggunakan generator angka acak kriptografis dengan panjang 32 byte. Token dikirim melalui cookie dengan atribut `HttpOnly` dan `SameSite=Lax`. Atribut `Secure` diaktifkan apabila `COOKIE_SECURE=true`. Database hanya menyimpan hash SHA-256 dari token.

### 5. Nginx Reverse Proxy

Nginx digunakan untuk meneruskan request frontend dan request `/api` menuju backend. Dengan pendekatan ini, browser menggunakan satu origin sehingga konfigurasi CORS tidak diperlukan untuk komunikasi frontend dan backend tersebut.

### 6. Database Migration

Migrasi database menggunakan SQL yang di-embed ke dalam binary Go dan dijalankan otomatis ketika backend dimulai. Setiap migrasi dicatat dalam tabel `schema_migrations`.

### 7. Password Hashing

Password pengguna diproses menggunakan bcrypt sebelum disimpan ke database. Library tambahan yang digunakan:

- `github.com/jackc/pgx`
- `golang.org/x/crypto/bcrypt`

---

## 🤖 AI Assistance

Dalam proses pengembangan **Apps Web KKI**, saya menggunakan **GitHub Copilot** sebagai AI Coding Assistant untuk membantu meningkatkan produktivitas dan efisiensi selama proses pengembangan aplikasi.

Pemanfaatan GitHub Copilot meliputi:

1. **Backend Development:** Membantu menyusun struktur kode Golang, REST API, HTTP handlers, middleware autentikasi, serta integrasi backend dengan database.

2. **Database & SQL:** Membantu penyusunan query PostgreSQL, migrasi database, transaksi, serta pengelolaan sesi pengguna.

3. **Frontend Development:** Membantu implementasi HTML, CSS, dan JavaScript serta integrasi frontend dengan endpoint REST API.

4. **Security Implementation:** Membantu mengevaluasi implementasi bcrypt, session management, cookie security, dan validasi input.

5. **Docker Configuration:** Membantu penyusunan Docker Compose, Dockerfile, environment variables, dan konfigurasi Nginx.

6. **Debugging & Code Improvement:** Membantu mengidentifikasi kesalahan, menganalisis permasalahan, mengevaluasi solusi, meningkatkan keterbacaan kode, serta menyusun dokumentasi proyek.

GitHub Copilot digunakan sebagai alat bantu selama proses pengembangan. Implementasi, penyesuaian, dan evaluasi hasil kode tetap menjadi bagian dari proses pengerjaan proyek.

---

## 📝 Implementation Notes

### 1. Bagaimana kata sandi disimpan dalam sistem Anda, dan mengapa Anda memilih cara tersebut?

Kata sandi pengguna disimpan dalam bentuk hash menggunakan algoritma bcrypt dengan cost bawaan sebesar 10. Implementasinya terdapat pada fungsi `handleRegister` di `backend/handlers.go`, sedangkan hasil hashing disimpan pada kolom `users.password_hash`. Bcrypt dipilih karena menggunakan salt acak pada setiap proses hashing dan memiliki proses komputasi yang relatif lambat sehingga meningkatkan biaya percobaan penebakan kata sandi apabila database mengalami kebocoran. Kata sandi yang melebihi batas 72 byte ditolak karena keterbatasan bcrypt, sedangkan verifikasi dilakukan menggunakan `bcrypt.CompareHashAndPassword`.

### 2. Bagaimana sistem Anda mendefinisikan sebuah sesi, dan pada berkas atau fungsi mana batas 2 sesi ditegakkan?

Satu sesi didefinisikan sebagai satu baris data pada tabel `sessions` yang dibuat setiap kali pengguna berhasil login dan terhubung dengan token acak pada cookie browser. Data sesi mencakup hash token, waktu kedaluwarsa, user agent, dan IP address. Pembatasan maksimal dua sesi aktif diterapkan pada fungsi `CreateSession` di `backend/store.go` menggunakan transaksi database dan `SELECT ... FOR UPDATE` untuk mengunci baris pengguna. Setelah sesi baru dibuat, sistem menghapus sesi yang lebih lama sehingga hanya dua sesi terbaru yang dipertahankan.

### 3. Apabila token atau sesi seorang pengguna dicuri, apa yang terjadi pada sistem Anda dan apa yang dapat dilakukan admin?

Apabila token sesi dicuri, pihak yang memilikinya berpotensi mengakses akun pengguna sampai sesi kedaluwarsa atau dicabut karena sistem belum mengikat sesi dengan perangkat tertentu. Masa berlaku sesi diatur melalui `SESSION_TTL_HOURS` dengan nilai bawaan 24 jam. Cookie `HttpOnly` membantu mengurangi risiko pencurian token melalui JavaScript akibat XSS, sedangkan database hanya menyimpan hash token. Admin dapat menggunakan fitur force logout melalui `handleForceLogout` di `backend/handlers.go`, yang memanggil `DeleteUserSessions` pada `backend/store.go` untuk menghapus seluruh sesi pengguna sehingga token yang sebelumnya digunakan tidak lagi berlaku.

### 4. Sebutkan dua kekurangan atau celah yang Anda sadari masih terdapat pada hasil kerja Anda.

Dua kekurangan yang masih terdapat pada implementasi aplikasi adalah belum tersedianya mekanisme rate limiting atau penguncian akun pada proses login sehingga percobaan brute force belum dibatasi, serta belum tersedianya fitur ganti dan reset kata sandi. Selain itu, sesi belum diikat berdasarkan karakteristik perangkat seperti user agent atau IP address, belum menggunakan token CSRF khusus, dan pengujian otomatis masih perlu dikembangkan.

### 5. Apabila diminta menambahkan fitur pengguna dapat keluar dari seluruh perangkat sekaligus, bagian kode mana yang akan Anda ubah?

Fungsi dasar penghapusan seluruh sesi pengguna sebenarnya sudah tersedia melalui `Store.DeleteUserSessions` pada `backend/store.go` dan telah digunakan oleh fitur force logout admin. Untuk menambahkan fitur logout dari seluruh perangkat milik sendiri, saya akan membuat handler baru, misalnya `handleLogoutAll`, pada `backend/handlers.go` yang mengambil ID pengguna melalui `currentUser(ctx)`, memanggil `DeleteUserSessions`, dan menghapus cookie autentikasi. Selanjutnya, saya akan menambahkan endpoint `POST /api/auth/logout-all` pada `backend/main.go` menggunakan middleware `requireAuth`, serta menambahkan tombol dan integrasi request pada `frontend/app.js`.

---

## 🔮 Future Improvements

Beberapa pengembangan yang dapat dilakukan selanjutnya:

- Implementasi rate limiting pada endpoint login.
- Fitur ganti dan reset password.
- Implementasi perlindungan CSRF khusus.
- Pengujian otomatis untuk backend dan frontend.
- Fitur logout dari seluruh perangkat.
- Peningkatan monitoring dan pencatatan aktivitas autentikasi.

---

## 📌 Conclusion

**Apps Web KKI** merupakan aplikasi authentication berbasis web yang dikembangkan sebagai bagian dari Asesmen Keterampilan Fullstack Developer PT Kuliner Kreasindo Inovasi.

Aplikasi ini berfokus pada implementasi REST API, autentikasi pengguna, otorisasi berbasis role, pengelolaan sesi, pembatasan jumlah sesi aktif, serta penerapan mekanisme keamanan dasar.

Melalui proyek ini, backend menggunakan Golang, database PostgreSQL, frontend HTML/CSS/JavaScript, serta deployment Docker Compose diintegrasikan dalam satu sistem aplikasi.

---

**Developed for Fullstack Developer Assessment**

**PT Kuliner Kreasindo Inovasi – Future Technology and Innovation (FTI)**