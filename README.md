# go-hmvc

Boilerplate **Go HMVC** — basecode reusable untuk membangun aplikasi web (backend + panel admin)
dengan pola yang mengikuti gaya **HMVC CodeIgniter** (base controller + base model dinamis),
memakai **Gin + GORM (MySQL)** dan tema **Mazer (Bootstrap 5)** + **DataTables** + **Select2**.

## Fitur

- Pola HMVC: `internal/modules/<nama>/` (handler + repo + routes).
- `app.BaseRepo` (padanan `MT_Model`): `fields`, `relations`, `select_conditions`, `select_additional`,
  DataTables server-side (`Search`), Select2 (`SelectSearch`), `GetOne`, `Save`, `Delete`, `Restore`,
  `ColumnsJSON` (kolom dinamis), activity log otomatis.
- `app.BaseHandler` (padanan `MT_Controller`): `RenderPage`, `Can`, JSON response, UserID.
- Auth (login + session, bcrypt), RBAC (menu + aksi, banyak role per user), Activity Log (old/new).
- UI: layout **Mazer** + sidebar/navbar, DataTables + Select2 + SweetAlert2.
- Migrasi **goose** (SQL, ter-embed) + seeder **superadmin**.
- Modul contoh **Pengguna (CRUD E2E)** sebagai acuan.

## Menjalankan

```bash
cp .env.example .env      # sesuaikan kredensial MySQL
go run ./cmd/server
```

Buka http://localhost:8080

Akun awal (dibuat otomatis oleh seeder):
- Email: `admin@example.com`
- Kata sandi: `admin123`

## Tema (warna & font)

Tema di-build dari source SCSS Mazer (file hasil ada di `web/static/vendor/mazer/css`).

- Ubah warna primary: `theme/scss/_variables.scss` -> `$blue`.
- Ubah font: `theme/scss/_variables.scss` (`$font-family-base`) + `theme/scss/_fonts.scss`.
- Rebuild: `make theme` (butuh Node/npm).

Toggle terang/gelap memakai `components/dark.js` + switch `#toggle-dark`.

## Struktur

```
cmd/server            # entrypoint
internal/app          # base: BaseHandler, BaseRepo, Field/Relation, RBAC, activity log, response
internal/config       # konfigurasi (.env)
internal/database     # koneksi GORM
internal/middleware   # auth + permission
internal/models       # model bersama (User, Role, Permission, ActivityLog, Setting)
internal/modules      # HMVC: auth, dashboard, user
internal/render       # renderer html/template (layout + partials + page)
internal/seed         # seeder (role, permission, superadmin)
migrations            # migrasi goose (embed)
web/templates         # layout, partials, pages
web/static            # assets (crud.js, dst)
```

## Menambah modul baru

1. Buat package `internal/modules/<modul>/`.
2. `repo.go` — definisikan `app.BaseRepo` (table, fields, relations, conditions).
3. `handler.go` — embed `*app.BaseHandler`, buat `Index`, `JSONSearch`, `JSONGetOne`, `JSONSave`, `JSONDelete`.
4. `routes.go` — daftarkan route (`Register`).
5. Daflarkan di `cmd/server/main.go`.
6. Halaman: `web/templates/pages/<modul>/index.html` (DataTables + modal).

Lisensi: MIT.
