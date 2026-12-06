// Utilitas CRUD generik untuk boilerplate Go HMVC.
function initCrudTable(cfg) {
  return $(cfg.table).DataTable({
    processing: true,
    serverSide: true,
    ajax: { url: cfg.url + '/json/search', type: 'POST' },
    columns: cfg.columns,
    order: [],
    pageLength: 10,
    language: {
      search: 'Cari:',
      lengthMenu: 'Tampil _MENU_ data',
      info: 'Menampilkan _START_ - _END_ dari _TOTAL_',
      infoEmpty: 'Tidak ada data',
      infoFiltered: '(difilter dari _MAX_ total)',
      zeroRecords: 'Data tidak ditemukan',
      processing: 'Memuat...',
      paginate: { previous: 'Sebelumnya', next: 'Berikutnya' }
    }
  });
}

function toastOk(msg) {
  Swal.fire({ toast: true, position: 'top-end', icon: 'success', title: msg || 'Berhasil', showConfirmButton: false, timer: 2000 });
}

function toastErr(msg) {
  Swal.fire({ toast: true, position: 'top-end', icon: 'error', title: msg || 'Gagal', showConfirmButton: false, timer: 3000 });
}

// Tombol aksi standar (ikon saja, sejajar horizontal).
// can: {edit, delete}; fn: {edit, delete}
function aksiIcons(id, opts) {
  opts = opts || {};
  var can = opts.can || (typeof CAN !== 'undefined' ? CAN : { edit: true, delete: true });
  var editFn = opts.editFn || 'openEdit';
  var deleteFn = opts.deleteFn || 'hapusData';
  var html = '<div class="aksi-cell d-flex flex-nowrap justify-content-center gap-1">';
  if (can.edit) {
    html += '<button type="button" class="btn btn-sm btn-icon btn-warning" title="Ubah" aria-label="Ubah" onclick="' + editFn + '(' + id + ')"><i class="bi bi-pencil-square"></i></button>';
  }
  if (can.delete) {
    html += '<button type="button" class="btn btn-sm btn-icon btn-danger" title="Hapus" aria-label="Hapus" onclick="' + deleteFn + '(' + id + ')"><i class="bi bi-trash"></i></button>';
  }
  html += '</div>';
  return html;
}
