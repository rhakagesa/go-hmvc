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
