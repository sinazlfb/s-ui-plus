(function () {
  var root = document.documentElement
  var stored = null
  try {
    stored = localStorage.getItem('sui-theme')
  } catch (e) {}
  if (stored === 'dark' || stored === 'light') {
    root.setAttribute('data-theme', stored)
  } else if (window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches) {
    root.setAttribute('data-theme', 'dark')
  }

  document.addEventListener('click', function (event) {
    var target = event.target
    if (!(target instanceof Element)) return

    var themeBtn = target.closest('[data-theme-toggle]')
    if (themeBtn) {
      var next = root.getAttribute('data-theme') === 'dark' ? 'light' : 'dark'
      root.setAttribute('data-theme', next)
      try {
        localStorage.setItem('sui-theme', next)
      } catch (e) {}
      document.querySelectorAll('[data-theme-toggle]').forEach(function (el) {
        el.setAttribute('aria-label', next === 'dark' ? 'Light theme' : 'Dark theme')
      })
      return
    }

    var copyBtn = target.closest('[data-copy]')
    if (copyBtn) {
      var value = copyBtn.getAttribute('data-copy') || ''
      var done = function () {
        var old = copyBtn.textContent
        copyBtn.textContent = copyBtn.getAttribute('data-copied') || 'OK'
        setTimeout(function () {
          copyBtn.textContent = old
        }, 1600)
      }
      if (navigator.clipboard && navigator.clipboard.writeText) {
        navigator.clipboard.writeText(value).then(done, done)
      } else {
        done()
      }
      return
    }

    var tab = target.closest('[data-tab]')
    if (tab) {
      var group = tab.closest('[data-tabs]')
      if (!group) return
      var name = tab.getAttribute('data-tab')
      group.querySelectorAll('[data-tab]').forEach(function (el) {
        el.classList.toggle('active', el === tab)
      })
      group.querySelectorAll('[data-panel]').forEach(function (el) {
        el.classList.toggle('active', el.getAttribute('data-panel') === name)
      })
    }
  })
})()
