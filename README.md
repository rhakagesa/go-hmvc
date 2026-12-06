# go-hmvc

Boilerplate **Go HMVC** — basecode reusable untuk membangun aplikasi web (backend + panel admin)
dengan pola yang mengikuti gaya **HMVC CodeIgniter** (`MT_Controller` / `MT_Model`), memakai:

- **Go + Gin** (HTTP)
- **GORM + MySQL/MariaDB** (database)
- **html/template** (server-rendered)
- **Mazer (Bootstrap 5)** + **DataTables (+Responsive)** + **Select2** + **SweetAlert2**
- Ikon: **Bootstrap Icons** + **FontAwesome** (semua asset **lokal**, tanpa CDN)
- Panel admin siap pakai: **Dashboard, Pengguna, Role & Akses (access tree), Pengaturan (upload logo + location picker)**

Tujuannya: tinggal **"comot"** komponen Mazer dan menyalin pola modul yang sudah ada.

---

## 1. Kebutuhan

- **Go** ≥ 1.21 (teruji di Go 1.27)
- **MySQL / MariaDB**
- **Node.js + npm** — _hanya_ untuk rebuild tema (opsional)

---

## 2. Menjalankan

```bash
cp .env.example .env      # sesuaikan kredensial MySQL
go run ./cmd/server
```

Buka **http://localhost:8080**.

Database `go_hmvc` **dibuat otomatis** bila belum ada. Saat start, aplikasi juga:
1. Menjalankan **migrasi** (goose, ter-embed).
2. Menjalankan **seeder** (role, permission dari katalog, setting, superadmin).

**Akun awal** (hanya dibuat jika tabel users masih kosong):

| Email | Kata sandi |
|---|---|
| `admin@example.com` | `admin123` |

> Ganti kata sandi & `SESSION_SECRET` sebelum produksi.

### Build binary

```bash
make build            # menghasilkan bin/server
./bin/server
```

> Catatan: template (`web/templates`) & asset (`web/static`) dibaca dari disk relatif ke folder kerja.
> Jalankan binary dari root repo (atau sesuaikan path bila perlu).

---

## 3. Konfigurasi `.env`

```
APP_NAME=Go HMVC
APP_ENV=local          # local | production
APP_PORT=8080
APP_URL=http://localhost:8080

DB_HOST=127.0.0.1
DB_PORT=3306
DB_NAME=go_hmvc
DB_USER=root
DB_PASS=

SESSION_SECRET=ganti-dengan-secret-acak
```

---

## 4. Struktur Folder

```
cmd/server/                 # entrypoint (wiring route & middleware)
internal/
  access/catalog.go         # KATALOG menu & aksi (sumber kebenaran RBAC)
  app/                      # BASE: BaseHandler, BaseRepo, Field/Relation, RBAC, activity log, nav
  config/                   # baca .env
  database/                 # koneksi GORM + create database
  middleware/auth.go        # cek sesi + muat permission
  migrations/               # goose + sql/ (ter-embed)
  models/                   # model bersama (User, Role, Permission, ActivityLog, Setting)
  modules/                  # ← HMVC
    auth/  dashboard/  user/  role/  setting/
  render/                   # renderer html/template (layout + partials + page)
  seed/                     # seeder (role, permission, superadmin, setting)
web/
  templates/
    layouts/{backend.html, auth.html}
    partials/{sidebar.html, navbar.html, flash.html}
    pages/<modul>/index.html
  static/
    css/app-custom.css
    js/crud.js
    vendor/                 # Mazer, fontawesome, select2, datatables, sweetalert2, google-sans
theme/                      # source SCSS Mazer + build tema (make theme)
```

---

## 5. Pola HMVC (padanan CI3)

| CodeIgniter 3 | Go (proyek ini) |
|---|---|
| `class` | `struct` |
| `extends MT_Controller` | embed `*app.BaseHandler` |
| `MT_Model` | `app.BaseRepo` |
| `$this->fields` | `BaseRepo.Fields` |
| `$this->relations` | `BaseRepo.Relations` |
| `select_conditions` | `BaseRepo.SelectConditions` |
| `select_additional` | `BaseRepo.SelectAdditional` |
| `check_access('PRODUK','OPEN')` | `BaseHandler.Can(c, "PRODUK", "OPEN")` |
| `render_page('produk', [...])` | `BaseHandler.RenderPage(c, "produk/index.html", ...)` |
| `json_search_data` | `POST /produk/json/search` |
| modul HMVC | folder `internal/modules/<nama>/` |

---

## 6. Menambah Modul Baru (langkah demi langkah)

Contoh: modul **Produk**.

### 6.1 Daftarkan menu & aksi (RBAC)
`internal/access/catalog.go` → tambahkan ke `menuList`:

```go
{
    Code: "PRODUK", Label: "Produk", Group: "system",
    Icon: "bi bi-box-seam", URL: "/produk",
    Actions: []Action{
        {Code: "OPEN", Label: "Lihat"},
        {Code: "CREATE", Label: "Tambah"},
        {Code: "EDIT", Label: "Ubah"},
        {Code: "DELETE", Label: "Hapus"},
    },
},
```

Menu otomatis muncul di **sidebar** (bila user punya `PRODUK:OPEN`) dan di **Access Tree** halaman Role.
Permission disinkronkan ke DB oleh seeder saat start.

### 6.2 Buat tabel (migrasi)
Tambahkan file goose baru di `internal/migrations/sql/` (mis. `20250101000002_create_produks.sql`):

```sql
-- +goose Up
CREATE TABLE IF NOT EXISTS produks (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  nama VARCHAR(255) NOT NULL,
  harga BIGINT NOT NULL DEFAULT 0,
  created_by BIGINT UNSIGNED NULL,
  updated_by BIGINT UNSIGNED NULL,
  deleted_by BIGINT UNSIGNED NULL,
  created_at DATETIME NULL,
  updated_at DATETIME NULL,
  deleted_at DATETIME NULL,
  PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- +goose Down
DROP TABLE IF EXISTS produks;
```

> **Penting:** setiap tabel yang dikelola `BaseRepo` **wajib** punya kolom
> `created_by, updated_by, deleted_by, created_at, updated_at, deleted_at`
> (userstamps + soft delete). Tanpa itu, `Save()`/`Delete()` akan error.

### 6.3 Repo — `internal/modules/produk/repo.go`

```go
package produk

import (
    "gorm.io/gorm"
    "github.com/rhakagesa/go-hmvc/internal/app"
)

func NewRepo(db *gorm.DB) *app.BaseRepo {
    return &app.BaseRepo{
        DB: db, Table: "produks", PK: "id", SortType: "desc",
        TextField: "nama", LogName: "Produk",
        Fields: []app.Field{
            {Field: "id", Title: "ID", Hidden: true},
            {Field: "nama", Title: "Nama", Searchable: true},
            {Field: "harga", Title: "Harga"},
            {Field: "kategori_nama", Title: "Kategori", Source: "kategoris.nama", Searchable: true},
        },
        Relations: []app.Relation{
            {Table: "kategoris", On: "kategoris.id = produks.kategori_id", Type: "left"},
        },
        SelectConditions: "produks.deleted_at IS NULL",
    }
}
```

`Fields` dipakai sekaligus untuk: SELECT, pencarian, kolom DataTables, dan (bila perlu) export.
- `Source` = ekspresi SQL/relasi (mis. `kategoris.nama`), akan di-`AS` sesuai `Field`.
- `Hidden: true` = ada di query tapi disembunyikan DataTables.

### 6.4 Handler — `internal/modules/produk/handler.go`

```go
package produk

import (
    "fmt"
    "github.com/gin-gonic/gin"
    "github.com/rhakagesa/go-hmvc/internal/app"
)

type Handler struct {
    *app.BaseHandler
    repo *app.BaseRepo
}

func NewHandler(b *app.BaseHandler) *Handler {
    return &Handler{BaseHandler: b, repo: NewRepo(b.DB)}
}

func (h *Handler) Index(c *gin.Context) {
    if !h.Can(c, "PRODUK", "OPEN") {
        c.String(403, "Akses ditolak")
        return
    }
    h.RenderPage(c, "produk/index.html", map[string]any{
        "title":       "Produk",
        "active_menu": "PRODUK",
        "columns":     h.repo.ColumnsJSON(),
        "can": map[string]bool{
            "create": h.Can(c, "PRODUK", "CREATE"),
            "edit":   h.Can(c, "PRODUK", "EDIT"),
            "delete": h.Can(c, "PRODUK", "DELETE"),
        },
    })
}

func (h *Handler) JSONSearch(c *gin.Context) {
    if !h.Can(c, "PRODUK", "OPEN") { app.Fail(c, "Akses ditolak"); return }
    app.JSON(c, h.repo.Search(app.ParseDataTables(c)))
}

func (h *Handler) JSONGetOne(c *gin.Context) {
    if !h.Can(c, "PRODUK", "OPEN") { app.Fail(c, "Akses ditolak"); return }
    id := c.PostForm("id")
    if id == "" { id = c.Query("id") }
    row, err := h.repo.GetOne(id)
    if err != nil { app.Fail(c, err.Error()); return }
    app.OK(c, "OK", row)
}

func (h *Handler) JSONSave(c *gin.Context) {
    var body map[string]any
    if err := c.ShouldBindJSON(&body); err != nil { app.Fail(c, "Data tidak valid"); return }

    isEdit := body["id"] != nil && fmt.Sprint(body["id"]) != "" && fmt.Sprint(body["id"]) != "0"
    perm := "CREATE"; if isEdit { perm = "EDIT" }
    if !h.Can(c, "PRODUK", perm) { app.Fail(c, "Akses ditolak"); return }

    id, err := h.repo.Save(c, body)
    if err != nil { app.Fail(c, err.Error()); return }
    app.OK(c, "Data berhasil disimpan", map[string]any{"id": id})
}

func (h *Handler) JSONDelete(c *gin.Context) {
    if !h.Can(c, "PRODUK", "DELETE") { app.Fail(c, "Akses ditolak"); return }
    id := c.PostForm("id")
    if id == "" { app.Fail(c, "ID tidak valid"); return }
    if err := h.repo.Delete(c, id); err != nil { app.Fail(c, err.Error()); return }
    app.OK(c, "Data berhasil dihapus", nil)
}
```

### 6.5 Routes — `internal/modules/produk/routes.go`

```go
package produk

import "github.com/gin-gonic/gin"

func Register(rg *gin.RouterGroup, h *Handler) {
    g := rg.Group("/produk")
    g.GET("", h.Index)
    g.POST("/json/search", h.JSONSearch)
    g.POST("/json/get_one", h.JSONGetOne)
    g.POST("/json/save", h.JSONSave)
    g.POST("/json/delete", h.JSONDelete)
}
```

### 6.6 Daftarkan di `cmd/server/main.go`

```go
import ".../internal/modules/produk"

// di dalam main(), setelah modul lain:
produk.Register(protected, produk.NewHandler(base))
```

### 6.7 Halaman — `web/templates/pages/produk/index.html`

Lihat acuan lengkap di `web/templates/pages/user/index.html`
(DataTables + modal + Select2 + aksi ikon). Inti-nya:

```html
{{define "content"}}
<div class="card">
  <div class="card-header d-flex justify-content-between align-items-center">
    <h5 class="mb-0">Daftar Produk</h5>
    {{if .can.create}}<button class="btn btn-primary btn-sm" onclick="openCreate()"><i class="bi bi-plus-lg"></i> Tambah</button>{{end}}
  </div>
  <div class="card-body">
    <table id="datatable" class="table table-striped table-hover" style="width:100%">
      <thead><tr>{{range .columns}}<th>{{.title}}</th>{{end}}<th style="width:1%">Aksi</th></tr></thead>
    </table>
  </div>
</div>
<!-- modal form ... -->
{{end}}

{{define "scripts"}}
<script>
const COLUMNS = {{toJSON .columns}};
const CAN = {{toJSON .can}};
let table;
$(function(){
  const cols = COLUMNS.map(function(c){ return { data: c.data, visible: c.visible !== false }; });
  cols.push({ data:'id', orderable:false, searchable:false, className:'text-center', render: function(id){ return aksiIcons(id); } });
  table = initCrudTable({ table:'#datatable', url:'/produk', columns: cols });
});
// openCreate(), openEdit(id), submit handler, hapusData(id) — lihat contoh di modul user/role
</script>
{{end}}
```

---

## 7. Referensi `BaseRepo`

```go
type BaseRepo struct {
    DB                  *gorm.DB
    Table               string
    PK                  string
    Fields              []Field
    Relations           []Relation
    SelectConditions    string   // mis. "produks.deleted_at IS NULL"
    SelectConditionArgs []any
    SelectAdditional    string   // ekspresi SELECT tambahan
    SortType            string   // "asc" | "desc"
    TextField           string   // field untuk label Select2
    LogName             string   // nama pada activity log
}
```

Method penting:
- `Search(SearchParams) DataTablesResult` — server-side DataTables.
- `SelectSearch(SelectParams) []map` — untuk Select2/autocomplete (`{id,text}`).
- `GetOne(id)` — satu baris sebagai `map`.
- `Save(c, data)` — insert/update + userstamps + activity log.
- `Delete(c, id)` / `Restore(c, id)` — soft delete + log.
- `ColumnsJSON()` — konfigurasi kolom DataTables.

Helper request: `app.ParseDataTables(c)`.

---

## 8. RBAC (menu + aksi)

- Tabel: `roles`, `permissions(menu, aksi, label, grup)`, `role_permissions`, `user_roles`.
- `h.Can(c, MENU, AKSI)` memeriksa izin; **`super_admin` selalu boleh**.
- **Access Tree** di halaman **Role & Akses** untuk mengatur izin per role.
- **Sidebar** dirender dari `internal/access/catalog.go` dan hanya menampilkan menu yang boleh diakses (`MENU:OPEN`).
- Menambah menu/aksi → cukup edit `catalog.go` (seeder sinkron ke DB saat start).

---

## 9. Activity Log

- Ditulis otomatis oleh `BaseRepo.Save/Delete/Restore`.
- Kolom: `subject_type`, `subject_id`, `causer_id`, `event` (`created/updated/deleted/restored`),
  `properties` (old/new).

---

## 10. UI & Komponen

- **DataTables** (server-side) + **Responsive** (`responsive: true`) — kolom otomatis collapse di mobile.
- **Select2** untuk dropdown pencarian.
- **SweetAlert2** untuk toast/konfirmasi (`toastOk`, `toastErr` di `web/static/js/crud.js`).
- **Aksi tabel** ikon saja (`aksiIcons(id)` — ubah/hapus) sejajar horizontal.
- Ikon: **Bootstrap Icons** (`bi bi-*`) — sudah dibundel di `app.css`; **FontAwesome** (`fa-*`) tersedia.
- **Toggle tema** di dropdown user: item **"Mode Gelap"/"Mode Terang"** yang label & ikonnya menyesuaikan tema aktif (`web/static/js/theme.js`).
- **Footer fixed** di bawah.
- **FilePond** (upload file) — contoh: upload **logo** di halaman **Pengaturan**
  (`POST /setting/json/upload`, file disimpan di `web/static/uploads/`).
- **Leaflet** (peta) — **location picker** di Pengaturan: klik peta / geser marker, tombol **Lokasi Saya** (GPS browser),
  dan **pencarian tempat** (Nominatim/OpenStreetMap) → mengisi `lokasi` = `lat,lng`.
  Peta & pencarian butuh koneksi internet; GPS butuh HTTPS/localhost.

Helper CRUD: `initCrudTable({ table, url, columns })` (lihat `web/static/js/crud.js`).

---

## 11. Tema (warna & font)

Tema **di-build** dari source SCSS Mazer; hasilnya ada di
`web/static/vendor/mazer/css/{app.css, app-dark.css, auth.css}`.

- **Warna base**: `theme/scss/_variables.scss` → `$blue` (sekarang `#18181B`, monokrom Charcoal).
- **Latar content**: `$body-bg` (`#f4f4f5`).
- **Font**: `$font-family-base` & `$font-family-sans-serif` (sekarang **Google Sans**) + `theme/scss/_fonts.scss`.
- **Rebuild**: `make theme` (butuh Node/npm; `theme/node_modules` di-`.gitignore`).

> Develop modul baru **tidak** perlu rebuild. Rebuild hanya bila mengubah **warna/font**.

Semua asset **lokal** (tanpa CDN). Extension yang belum di-vendor (mis. ApexCharts, flatpickr)
bisa disalin dari `.vendor-src/mazer/` (lokal, gitignored) ke `web/static/vendor/`.

---

## 12. Migrasi & Seed

- Migrasi: `internal/migrations/sql/*.sql` (format **goose**), di-embed & dijalankan saat start.
- Seeder: `internal/seed/seed.go` — role dasar, sinkron permission dari katalog, superadmin, setting.
- Reset DB lokal: `DROP DATABASE go_hmvc;` lalu jalankan server lagi.

---

## 13. Konvensi

- Semua tabel yang dikelola `BaseRepo`: **userstamps** (`created_by/updated_by/deleted_by`) + **soft delete** (`deleted_at`).
- Transaksi/CRUD lewat `BaseRepo` agar **activity log** & userstamps otomatis.
- Handler selalu cek izin (`h.Can(...)`) sebelum aksi.

---

## 14. Modul Bawaan & Cara Pakai

- **Dashboard** (`/dashboard`) — ringkasan jumlah Pengguna / Role / Aktivitas.
- **Pengguna** (`/user`) — CRUD user (tambah/ubah/hapus dengan soft delete) + atur **role** (Select2).
  Jadi **acuan pola** untuk modul buatan sendiri (lihat bagian 6).
- **Role & Akses** (`/role`) — kelola role + **Access Tree** (centang menu & aksi) yang disimpan ke `role_permissions`.
  Gunakan untuk mengatur hak akses tiap role. `super_admin` otomatis punya semua akses.
- **Pengaturan** (`/setting`) — data aplikasi (single row):
  - **Nama aplikasi** & **logo** — upload logo via **FilePond** (tersimpan di `web/static/uploads/`).
    Nama & logo otomatis muncul di **sidebar** dan **judul halaman**.
  - **Location picker** via **Leaflet**: klik peta / geser marker, tombol **Lokasi Saya** (GPS browser),
    atau **cari tempat** (Nominatim/OpenStreetMap). Hasil tersimpan sebagai `lat,lng` di `lokasi`.
  - Timezone, alamat, telepon, dan **media sosial** (facebook, instagram, twitter/X, youtube, tiktok, whatsapp).

> Akun awal: `admin@example.com` / `admin123` (role `super_admin`).

---

## 15. Lisensi

MIT.