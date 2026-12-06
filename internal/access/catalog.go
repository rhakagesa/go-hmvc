package access

// Katalog menu & aksi terpusat (sumber kebenaran RBAC).
// Menambah modul baru = daftarkan Menu + Actions di sini.

type Action struct {
	Code  string
	Label string
}

type Menu struct {
	Code    string
	Label   string
	Group   string
	Icon    string
	URL     string
	Actions []Action
}

type Group struct {
	Code  string
	Label string
}

var groupList = []Group{
	{Code: "system", Label: "System"},
}

var menuList = []Menu{
	{
		Code: "DASHBOARD", Label: "Dashboard", Group: "system",
		Icon: "bi bi-grid-fill", URL: "/dashboard",
		Actions: []Action{{Code: "OPEN", Label: "Lihat"}},
	},
	{
		Code: "USER", Label: "Pengguna", Group: "system",
		Icon: "bi bi-people-fill", URL: "/user",
		Actions: []Action{
			{Code: "OPEN", Label: "Lihat"},
			{Code: "CREATE", Label: "Tambah"},
			{Code: "EDIT", Label: "Ubah"},
			{Code: "DELETE", Label: "Hapus"},
		},
	},
	{
		Code: "ROLE", Label: "Role & Akses", Group: "system",
		Icon: "bi bi-shield-lock-fill", URL: "/role",
		Actions: []Action{
			{Code: "OPEN", Label: "Lihat"},
			{Code: "CREATE", Label: "Tambah"},
			{Code: "EDIT", Label: "Ubah"},
			{Code: "DELETE", Label: "Hapus"},
		},
	},
	{
		Code: "SETTING", Label: "Pengaturan", Group: "system",
		Icon: "bi bi-gear-fill", URL: "/setting",
		Actions: []Action{
			{Code: "OPEN", Label: "Lihat"},
			{Code: "EDIT", Label: "Ubah"},
		},
	},
}

// Groups mengembalikan daftar grup.
func Groups() []Group { return groupList }

// Menus mengembalikan daftar menu.
func Menus() []Menu { return menuList }

// MenuByCode mencari menu berdasarkan kode.
func MenuByCode(code string) (Menu, bool) {
	for _, m := range menuList {
		if m.Code == code {
			return m, true
		}
	}
	return Menu{}, false
}

// GroupLabel mengembalikan label grup.
func GroupLabel(code string) string {
	for _, g := range groupList {
		if g.Code == code {
			return g.Label
		}
	}
	return code
}
