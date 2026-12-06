# go-hmvc

Boilerplate **Go** untuk aplikasi web + panel admin. Server-rendered (Gin + GORM + `html/template`)
dengan tema **Mazer (Bootstrap 5)**, **DataTables (Responsive)**, **Select2**, **SweetAlert2**.
Semua asset **lokal** (tanpa CDN) dan sudah termasuk autentikasi + hak akses (role & akses).

Panduan ini fokus **cara memakai** project.

---

## Kebutuhan

- **Go** ≥ 1.21
- **MySQL / MariaDB**
- **Node.js + npm** — hanya bila ingin mengubah tema (warna/font)

---

## Instalasi & Menjalankan

```bash
cp .env.example .env     # sesuaikan kredensial MySQL
go run ./cmd/server
```

Buka **http://localhost:8080**. Database dibuat otomatis, migrasi & data awal dijalankan saat start.

**Akun awal:**

| Email | Kata sandi |
|---|---|
| `admin@example.com` | `admin123` |

> Ganti kata sandi & `SESSION_SECRET` sebelum dipakai produksi.

**Build binary:**

```bash
make build      # -> bin/server
```

---

## Konfigurasi `.env`

| Variabel | Keterangan |
|---|---|
| `APP_ENV` | `local` / `production`. Di `production`, detail error disembunyikan. |
| `APP_PORT` | Port server (default `8080`). |
| `DB_HOST` `DB_PORT` `DB_NAME` `DB_USER` `DB_PASS` | Koneksi MySQL/MariaDB. |
| `SESSION_SECRET` | Kunci sesi. **Wajib** diisi acak ≥ 32 karakter saat `production`. |

Cara cepat membuat secret acak: `openssl rand -hex 32`.

---

## Cara Pakai (halaman bawaan)

- **Dashboard** (`/dashboard`) — ringkasan jumlah Pengguna, Role, dan Aktivitas.
- **Pengguna** (`/user`) — tambah/ubah/hapus user (soft delete) dan atur **role**-nya.
- **Role & Akses** (`/role`) — buat role, lalu centang menu & aksi pada **Access Tree**.
  Menu di sidebar otomatis mengikuti hak akses user. Role `super_admin` punya semua akses.
- **Pengaturan** (`/setting`) — identitas aplikasi:
  - **Nama** & **logo** (upload gambar). Nama/logo otomatis tampil di sidebar & judul.
  - **Lokasi**: klik peta, geser marker, tombol **Lokasi Saya** (GPS), atau **cari tempat** → tersimpan sebagai `lat,lng`.
  - Timezone, alamat, telepon, dan media sosial.

Tema terang/gelap: **klik item "Mode Gelap"/"Mode Terang"** di dropdown pengguna (kanan atas).

---

## Menambah Modul Baru (ringkas)

1. Daftarkan menu & aksinya di `internal/access/catalog.go` (agar muncul di sidebar & Access Tree).
2. Buat tabel (migrasi `internal/migrations/sql/*.sql`). Sertakan kolom:
   `created_by, updated_by, deleted_by, created_at, updated_at, deleted_at`.
3. Buat package `internal/modules/<nama>/`:
   - `repo.go` — definisikan `app.BaseRepo` (`Table`, `Fields`, `Relations`, `SelectConditions`).
   - `handler.go` — embed `*app.BaseHandler`; buat `Index`, `JSONSearch`, `JSONGetOne`, `JSONSave`, `JSONDelete`
     (contoh: `internal/modules/user/`).
   - `routes.go` — `Register(...)`.
4. Daftarkan di `cmd/server/main.go`.
5. Buat halaman `web/templates/pages/<nama>/index.html` (contoh: `web/templates/pages/user/index.html`).

---

## Tema (warna & font)

Ubah **warna** atau **font**, lalu rebuild:

- Warna: `theme/scss/_variables.scss` → `$blue`.
- Font: `theme/scss/_variables.scss` (`$font-family-base`, `$font-family-sans-serif`) & `theme/scss/_fonts.scss`.
- Rebuild: **`make theme`** (butuh Node/npm).

Develop modul baru **tidak** perlu rebuild — cukup pakai CSS yang sudah ada.

---

## Catatan Keamanan

- Jalankan dengan `APP_ENV=production` di server produksi (error detail otomatis disembunyikan).
- Isi **`SESSION_SECRET`** dengan nilai acak ≥ 32 karakter (produksi akan menolak start bila tidak).
- Di produksi gunakan **HTTPS** (cookie sesi otomatis `Secure`).
- Login dibatasi percobaan (anti brute force) dan respons diberi header keamanan dasar.
- Jangan meletakkan file sensitif (`.env`, dump DB) di dalam web root.

---

## Deploy

```bash
make build
APP_ENV=production ./bin/server
```

Letakkan di belakang reverse proxy (Nginx/Caddy) dengan **HTTPS**. Jalankan dari root repo
(template & asset dibaca dari `web/`).

---

## Lisensi

MIT.
