package app

// Field mendeskripsikan satu kolom (padanan elemen $fields di MT_Model).
// Dipakai sekaligus untuk: SELECT, pencarian, kolom DataTables, dan export.
type Field struct {
	Field      string // nama field/alias
	Title      string // judul kolom
	Source     string // ekspresi SQL / relasi, mis. "kategoris.nama"
	Searchable bool
	Hidden     bool
	Exportable bool
	Permission string // opsional: butuh izin agar kolom tampil
}

// Relation mendeskripsikan JOIN (padanan $relations).
type Relation struct {
	Table string
	On    string
	Type  string // "left" | "inner"
}

// SearchParams adalah parameter request DataTables / pencarian.
type SearchParams struct {
	Draw       int
	Start      int
	Length     int
	Search     string
	SortColumn string
	SortType   string
}

// DataTablesResult adalah respons standar DataTables server-side.
type DataTablesResult struct {
	Draw            int              `json:"draw"`
	Data            []map[string]any `json:"data"`
	RecordsTotal    int64            `json:"recordsTotal"`
	RecordsFiltered int64            `json:"recordsFiltered"`
}

// SelectParams adalah parameter untuk Select2/autocomplete.
type SelectParams struct {
	Q         string
	Page      int
	Limit     int
	IDField   string
	TextField string
}
