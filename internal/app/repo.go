package app

import (
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// BaseRepo adalah padanan MT_Model: konfigurasi tabel + fields + relations,
// lalu seluruh operasi CRUD/DataTables/Select2 tersedia otomatis.
type BaseRepo struct {
	DB                  *gorm.DB
	Table               string
	PK                  string
	Fields              []Field
	Relations           []Relation
	SelectConditions    string
	SelectConditionArgs []any
	SelectAdditional    string
	SortType            string
	TextField           string // untuk Select2 (default: field pertama yang tampil/tidak hidden)
	LogName             string // nama log aktivitas (default: Table)
}

func (r *BaseRepo) pk() string {
	if r.PK != "" {
		return r.PK
	}
	return "id"
}

func (r *BaseRepo) selectClause() string {
	parts := make([]string, 0, len(r.Fields)+1)
	for _, f := range r.Fields {
		if f.Source != "" {
			parts = append(parts, f.Source+" AS "+f.Field)
		} else {
			parts = append(parts, r.Table+"."+f.Field)
		}
	}
	sel := strings.Join(parts, ", ")
	if r.SelectAdditional != "" {
		sel += ", " + r.SelectAdditional
	}
	return sel
}

func (r *BaseRepo) searchWhere(q string) (string, []any) {
	var conds []string
	var args []any
	for _, f := range r.Fields {
		if !f.Searchable {
			continue
		}
		col := r.Table + "." + f.Field
		if f.Source != "" {
			col = f.Source
		}
		conds = append(conds, col+" LIKE ?")
		args = append(args, "%"+q+"%")
	}
	if len(conds) == 0 {
		return "", nil
	}
	return "(" + strings.Join(conds, " OR ") + ")", args
}

// build membuat query baru (selalu fresh agar tidak membawa kondisi sebelumnya).
func (r *BaseRepo) build(search string) *gorm.DB {
	db := r.DB.Table(r.Table)
	for _, rel := range r.Relations {
		jt := "LEFT JOIN"
		if strings.EqualFold(rel.Type, "inner") {
			jt = "INNER JOIN"
		}
		db = db.Joins(jt + " " + rel.Table + " ON " + rel.On)
	}
	if r.SelectConditions != "" {
		db = db.Where(r.SelectConditions, r.SelectConditionArgs...)
	}
	if s := strings.TrimSpace(search); s != "" {
		if cond, args := r.searchWhere(s); cond != "" {
			db = db.Where(cond, args...)
		}
	}
	return db
}

// resolveSort menerjemahkan nama kolom DataTables menjadi ekspresi SQL yang valid.
func (r *BaseRepo) resolveSort(col string) string {
	for _, f := range r.Fields {
		if f.Field == col {
			if f.Source != "" {
				return f.Field // alias
			}
			return r.Table + "." + f.Field
		}
	}
	return r.Table + "." + r.pk()
}

// Search menjalankan query DataTables server-side.
func (r *BaseRepo) Search(p SearchParams) DataTablesResult {
	length := p.Length
	if length == 0 {
		length = 10
	}

	var total int64
	r.build("").Count(&total)

	var filtered int64
	r.build(p.Search).Count(&filtered)

	sortCol := r.resolveSort(p.SortColumn)
	sortType := strings.ToLower(p.SortType)
	if sortType != "asc" && sortType != "desc" {
		sortType = strings.ToLower(r.SortType)
		if sortType != "asc" && sortType != "desc" {
			sortType = "desc"
		}
	}

	rows := []map[string]any{}
	q := r.build(p.Search).Select(r.selectClause()).Order(sortCol + " " + sortType)
	if length != -1 {
		q = q.Limit(length).Offset(p.Start)
	}
	q.Find(&rows)

	return DataTablesResult{Draw: p.Draw, Data: rows, RecordsTotal: total, RecordsFiltered: filtered}
}

// ColumnsJSON menghasilkan konfigurasi kolom untuk DataTables.
func (r *BaseRepo) ColumnsJSON() []map[string]any {
	out := make([]map[string]any, 0, len(r.Fields))
	for _, f := range r.Fields {
		col := map[string]any{"data": f.Field, "title": f.Title}
		if f.Hidden {
			col["visible"] = false
		}
		out = append(out, col)
	}
	return out
}

// VisibleFields mengembalikan kolom yang tampil (untuk header tabel server-side).
func (r *BaseRepo) VisibleFields() []Field {
	out := make([]Field, 0, len(r.Fields))
	for _, f := range r.Fields {
		if f.Hidden {
			continue
		}
		out = append(out, f)
	}
	return out
}

// GetOne mengambil satu baris sebagai map.
func (r *BaseRepo) GetOne(id any) (map[string]any, error) {
	rows := []map[string]any{}
	err := r.build("").Select(r.selectClause()).Where(r.Table+"."+r.pk()+" = ?", id).Limit(1).Find(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return map[string]any{}, nil
	}
	return rows[0], nil
}

// SelectSearch untuk Select2/autocomplete: mengembalikan [{id, text}].
func (r *BaseRepo) SelectSearch(p SelectParams) []map[string]any {
	if p.Limit <= 0 {
		p.Limit = 20
	}
	if p.Page <= 0 {
		p.Page = 1
	}
	idField := r.pk()
	if p.IDField != "" {
		idField = p.IDField
	}
	textField := p.TextField
	if textField == "" {
		textField = r.TextField
	}
	if textField == "" {
		for _, f := range r.Fields {
			if !f.Hidden {
				textField = f.Field
				break
			}
		}
	}

	q := r.build("")
	if strings.TrimSpace(p.Q) != "" {
		col := r.Table + "." + textField
		for _, f := range r.Fields {
			if f.Field == textField && f.Source != "" {
				col = f.Source
			}
		}
		q = q.Where(col+" LIKE ?", "%"+p.Q+"%")
	}

	rows := []map[string]any{}
	q.Select(r.Table + "." + idField + " AS _id, " + textField + " AS _text").
		Order(textField + " asc").
		Limit(p.Limit).
		Offset((p.Page - 1) * p.Limit).
		Find(&rows)

	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, map[string]any{"id": row["_id"], "text": row["_text"]})
	}
	return out
}

// Save menyimpan (insert/update) data map, mengisi userstamps, dan mencatat activity log.
func (r *BaseRepo) Save(c *gin.Context, data map[string]any) (uint64, error) {
	userID := UserID(c)
	now := time.Now()

	idVal, hasID := data[r.pk()]
	isEdit := hasID && !isEmptyValue(idVal) && toUint64(idVal) != 0

	// Jangan pernah percaya kolom terlarang dari client (userstamps & soft-delete).
	for _, k := range []string{"created_by", "updated_by", "deleted_by", "created_at", "updated_at", "deleted_at"} {
		delete(data, k)
	}

	if isEdit {
		id := toUint64(idVal)
		old, _ := r.GetOne(id)
		delete(data, r.pk())
		data["updated_by"] = userID
		data["updated_at"] = now
		if err := r.DB.Table(r.Table).Where(r.pk()+" = ?", id).Updates(data).Error; err != nil {
			return 0, err
		}
		LogActivity(r.DB, userID, r.logName(), id, "updated", "Mengubah data "+r.logName(), changedProps(old, data))
		return id, nil
	}

	delete(data, r.pk())
	data["created_by"] = userID
	data["created_at"] = now
	data["updated_at"] = now

	var newID uint64
	err := r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Table(r.Table).Create(data).Error; err != nil {
			return err
		}
		return tx.Raw("SELECT LAST_INSERT_ID()").Scan(&newID).Error
	})
	if err != nil {
		return 0, err
	}
	LogActivity(r.DB, userID, r.logName(), newID, "created", "Menambah data "+r.logName(), map[string]any{"attributes": data})
	return newID, nil
}

// Delete melakukan soft delete + userstamps + activity log.
func (r *BaseRepo) Delete(c *gin.Context, id any) error {
	userID := UserID(c)
	now := time.Now()
	old, _ := r.GetOne(id)
	if err := r.DB.Table(r.Table).Where(r.pk()+" = ?", id).
		Updates(map[string]any{"deleted_at": now, "deleted_by": userID, "updated_at": now}).Error; err != nil {
		return err
	}
	LogActivity(r.DB, userID, r.logName(), toUint64(id), "deleted", "Menghapus data "+r.logName(), map[string]any{"old": old})
	return nil
}

// Restore mengembalikan data yang di-soft-delete.
func (r *BaseRepo) Restore(c *gin.Context, id any) error {
	userID := UserID(c)
	if err := r.DB.Table(r.Table).Where(r.pk()+" = ?", id).
		Updates(map[string]any{"deleted_at": nil, "deleted_by": nil, "updated_by": userID}).Error; err != nil {
		return err
	}
	LogActivity(r.DB, userID, r.logName(), toUint64(id), "restored", "Memulihkan data "+r.logName(), nil)
	return nil
}

func (r *BaseRepo) logName() string {
	if r.LogName != "" {
		return r.LogName
	}
	return r.Table
}

// --- helper internal ---

func isEmptyValue(v any) bool {
	if v == nil {
		return true
	}
	switch t := v.(type) {
	case string:
		return t == ""
	case float64:
		return t == 0
	case int:
		return t == 0
	case uint64:
		return t == 0
	}
	return false
}

func toUint64(v any) uint64 {
	switch t := v.(type) {
	case uint64:
		return t
	case int:
		return uint64(t)
	case int64:
		return uint64(t)
	case float64:
		return uint64(t)
	case string:
		n, _ := strconv.ParseUint(t, 10, 64)
		return n
	}
	return 0
}

func changedProps(old, data map[string]any) map[string]any {
	oldSub := map[string]any{}
	newSub := map[string]any{}
	for k, v := range data {
		if k == "updated_by" || k == "updated_at" || k == "created_by" || k == "created_at" {
			continue
		}
		newSub[k] = v
		if ov, ok := old[k]; ok {
			oldSub[k] = ov
		}
	}
	return map[string]any{"old": oldSub, "attributes": newSub}
}
