// Toggle tema terang/gelap lewat item menu (label & ikon menyesuaikan tema saat ini).
(function () {
  function currentTheme() {
    return document.documentElement.getAttribute('data-bs-theme') === 'dark' ? 'dark' : 'light';
  }

  function refresh() {
    var link = document.getElementById('themeToggleAction');
    if (!link) return;
    var icon = document.getElementById('themeToggleIcon');
    var text = document.getElementById('themeToggleText');
    if (currentTheme() === 'dark') {
      // tema saat ini gelap -> aksi berikutnya "Mode Terang"
      if (icon) icon.className = 'icon-mid bi bi-sun me-2';
      if (text) text.textContent = 'Mode Terang';
    } else {
      if (icon) icon.className = 'icon-mid bi bi-moon-stars me-2';
      if (text) text.textContent = 'Mode Gelap';
    }
  }

  function apply(theme) {
    if (typeof window.setTheme === 'function') {
      window.setTheme(theme, true);
    } else {
      document.documentElement.setAttribute('data-bs-theme', theme);
      if (document.body) document.body.classList.add(theme);
      try { localStorage.setItem('theme', theme); } catch (e) {}
    }
  }

  function init() {
    var link = document.getElementById('themeToggleAction');
    if (link) {
      link.addEventListener('click', function (e) {
        e.preventDefault();
        apply(currentTheme() === 'dark' ? 'light' : 'dark');
        refresh();
      });
    }
    refresh();
  }

  if (document.readyState !== 'loading') init();
  else document.addEventListener('DOMContentLoaded', init);
})();
