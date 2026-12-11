(function () {
  var $ = function (s, r) { return (r || document).querySelector(s); };
  var $$ = function (s, r) { return Array.prototype.slice.call((r || document).querySelectorAll(s)); };
  var ARABIC = /[؀-ۿ]/;
  var store = {
    get: function (k) { try { return JSON.parse(localStorage.getItem(k)) || []; } catch (e) { return []; } },
    set: function (k, v) { localStorage.setItem(k, JSON.stringify(v)); }
  };
  function toast(msg) {
    var t = $('#toast'); t.textContent = msg; t.classList.add('on');
    clearTimeout(toast.h); toast.h = setTimeout(function () { t.classList.remove('on'); }, 1600);
  }
  function copy(text) {
    var done = function () { toast('Copied to clipboard'); };
    if (navigator.clipboard) navigator.clipboard.writeText(text).then(done); else {
      var a = document.createElement('textarea'); a.value = text; document.body.appendChild(a); a.select(); document.execCommand('copy'); a.remove(); done();
    }
  }
  function esc(s) { return s.replace(/[&<>"]/g, function (c) { return { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]; }); }
  function speak(text, lang) {
    if (!('speechSynthesis' in window)) return toast('Pronunciation is not supported');
    speechSynthesis.cancel();
    var u = new SpeechSynthesisUtterance(text); u.lang = lang; speechSynthesis.speak(u);
  }
  function icon(name) { return '<svg class="i"><use href="#i-' + name + '"/></svg>'; }
  function toggleFav(id) {
    var f = store.get('fav'), i = f.indexOf(id);
    if (i >= 0) f.splice(i, 1); else f.unshift(id);
    store.set('fav', f);
    toast(i >= 0 ? 'Removed from favorites' : 'Added to favorites');
    return i < 0;
  }
  function paintFav(btn, id) {
    var on = store.get('fav').indexOf(id) >= 0;
    btn.setAttribute('aria-pressed', on);
    btn.setAttribute('aria-label', on ? 'Remove from favorites' : 'Add to favorites');
    btn.innerHTML = icon(on ? 'heart-on' : 'heart');
  }
  function bounce(btn) { btn.classList.remove('pop'); void btn.offsetWidth; btn.classList.add('pop'); }
  function shareWord(title, text, url) {
    var data = { title: title, text: text, url: url };
    if (navigator.share) navigator.share(data).catch(function () {}); else copy(url);
  }
  function cardHtml(e) {
    return '<article class="card entry" data-id="' + e.id + '">' +
      (e.malay ? '<div class="blk"><div class="lbl"><i></i>Melayu</div><p class="ms">' + esc(e.malay) + '</p></div>' : '') +
      '<div class="blk"><div class="lbl"><i></i>Arab</div><p class="ar" lang="ar" dir="rtl">' + esc(e.arabic) + (e.form ? ' : ' + esc(e.form) : '') + '</p></div>' +
      (e.english ? '<div class="blk"><div class="lbl"><i></i>English</div><p class="en" lang="en">' + esc(e.english) + '</p></div>' : '') +
      '<div class="acts"><button type="button" class="icon fav" data-id="' + e.id + '"></button>' +
      '<button type="button" class="icon share" data-slug="' + e.slug + '" aria-label="Share">' + icon('share') + '</button>' +
      '<a class="details" href="/word/' + e.slug + '">Details ' + icon('next') + '</a></div></article>';
  }
  // favorite and share buttons on any list of cards
  function wireCards(root) {
    $$('.fav[data-id]', root).forEach(function (b) {
      var id = +b.dataset.id; paintFav(b, id);
      b.onclick = function () { toggleFav(id); paintFav(b, id); bounce(b); };
    });
    $$('.share[data-slug]', root).forEach(function (b) {
      b.onclick = function () {
        var card = b.closest('.entry');
        shareWord($('.ar', card).textContent.trim(), $$('.ms,.en', card).map(function (p) { return p.textContent.trim(); }).join(' · '), location.origin + '/word/' + b.dataset.slug);
      };
    });
  }

  // press / anywhere to start searching
  document.addEventListener('keydown', function (e) {
    var t = e.target.tagName;
    if (e.key !== '/' || e.metaKey || e.ctrlKey || e.altKey || t === 'INPUT' || t === 'TEXTAREA') return;
    e.preventDefault();
    var field = $('#q');
    if (field) { field.focus(); field.select(); } else location.href = '/';
  });

  // search
  var q = $('#q');
  if (q) {
    var results = $('.results');
    var box = $('#suggest'), clear = $('#clear'), mic = $('#mic'), form = q.form, timer, active = -1;
    var lang = function () { var c = $('input[name=l]:checked'); return c ? c.value : 'ar'; };
    var pick = function (code) { var r = $('input[name=l][value=' + code + ']'); if (r) r.checked = true; };
    var placeholder = function () { q.placeholder = q.dataset['ph' + lang().charAt(0).toUpperCase() + lang().slice(1)] || q.placeholder; };
    var sync = function () { clear.hidden = !q.value; };
    // each language tab remembers its own text for the session
    var texts; try { texts = JSON.parse(sessionStorage.getItem('tabText')) || {}; } catch (e) { texts = {}; }
    var current = lang();
    var remember = function (code, text) { texts[code] = text; sessionStorage.setItem('tabText', JSON.stringify(texts)); };
    if (q.value) remember(current, q.value);
    sync(); placeholder();
    clear.onclick = function () { q.value = ''; remember(current, ''); sync(); box.hidden = true; q.focus(); };
    $$('input[name=l]').forEach(function (r) {
      r.onchange = function () {
        remember(current, q.value.trim());
        current = lang(); placeholder(); box.hidden = true;
        var text = texts[current] || '';
        if (text) location.href = '/?q=' + encodeURIComponent(text) + '&l=' + current;
        else if (results) location.href = '/?l=' + current;
        else { q.value = ''; sync(); q.focus(); }
      };
    });
    q.oninput = function () {
      sync(); clearTimeout(timer);
      if (ARABIC.test(q.value)) pick('ar');
      current = lang(); remember(current, q.value);
      placeholder();
      timer = setTimeout(function () {
        var v = q.value.trim();
        if (v.length < 2) { box.hidden = true; return; }
        fetch('/api/suggest?q=' + encodeURIComponent(v) + '&l=' + lang()).then(function (r) { return r.json(); }).then(function (list) {
          if (q.value.trim() !== v) return;
          active = -1;
          box.innerHTML = list.map(function (w) { return '<li>' + esc(w) + '</li>'; }).join('');
          box.hidden = !list.length;
        });
      }, 120);
    };
    box.onmousedown = function (e) { if (e.target.tagName === 'LI') { q.value = e.target.textContent; form.submit(); } };
    q.addEventListener('keydown', function (e) {
      if (e.key !== 'Escape' || !box.hidden) return;
      if (q.value) { q.value = ''; remember(current, ''); sync(); } else q.blur();
    });
    q.onkeydown = function (e) {
      var items = $$('li', box); if (box.hidden || !items.length) return;
      if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
        e.preventDefault(); active = (active + (e.key === 'ArrowDown' ? 1 : -1) + items.length) % items.length;
        items.forEach(function (li, i) { li.classList.toggle('on', i === active); }); q.value = items[active].textContent;
      }
      if (e.key === 'Escape') box.hidden = true;
    };
    document.addEventListener('click', function (e) { if (!form.contains(e.target)) box.hidden = true; });
    form.onsubmit = function () {
      var v = q.value.trim(); if (!v) return false;
      var h = store.get('history').filter(function (x) { return x.q !== v; }); h.unshift({ q: v, l: lang() }); store.set('history', h.slice(0, 30));
    };

    // voice search, only where the browser offers speech recognition
    var Rec = window.SpeechRecognition || window.webkitSpeechRecognition;
    if (Rec) {
      mic.hidden = false;
      mic.onclick = function () {
        var r = new Rec(); r.lang = { ar: 'ar-SA', ms: 'ms-MY', en: 'en-US' }[lang()]; r.interimResults = false;
        r.onresult = function (e) { q.value = e.results[0][0].transcript; form.submit(); };
        r.onerror = function () { toast('Voice search is not available'); };
        r.start(); toast('Listening…');
      };
    }

    // highlight + load more
    var mark = function (root) {
      var term = results && results.dataset.q; if (!term || ARABIC.test(term)) return;
      var re = new RegExp('(' + term.replace(/[.*+?^${}()|[\]\\]/g, '\\$&') + ')', 'ig');
      $$('.ms,.en', root).forEach(function (p) { p.innerHTML = esc(p.textContent).replace(re, '<mark>$1</mark>'); });
    };
    if (results) {
      mark(results); wireCards(results);
      results.addEventListener('click', function (e) {
        var more = e.target.closest('#more'); if (!more) return;
        e.preventDefault(); more.textContent = '…';
        fetch(more.href + '&fragment=results').then(function (r) { return r.text(); }).then(function (html) {
          var tmp = document.createElement('div'); tmp.innerHTML = html; more.remove(); $$('.entry', tmp).forEach(function (c, n) { c.style.setProperty('--i', n); }); mark(tmp); wireCards(tmp);
          $('#list').append.apply($('#list'), Array.prototype.slice.call(tmp.childNodes));
        });
      });
    }
  }

  // detail page
  var d = $('.detail');
  if (d) {
    var id = +d.dataset.id, ar = $('#arabic'), fav = $('#fav');
    var hist = store.get('viewed').filter(function (x) { return x !== id; }); hist.unshift(id); store.set('viewed', hist.slice(0, 60));
    paintFav(fav, id);
    fav.onclick = function () { toggleFav(id); paintFav(fav, id); bounce(fav); };
    var arabicText = function () { return $$('.main,.sub', ar).map(function (n) { return n.textContent.trim(); }).join(' : '); };
    var meanings = function () { return $$('.t').map(function (t) { return t.textContent.trim(); }); };
    ar.onclick = function () { copy(arabicText()); };
    $$('.mean').forEach(function (m) {
      $('.cp', m).onclick = function () { copy($('.t', m).textContent.trim()); };
      $('.say', m).onclick = function () { speak($('.t', m).textContent, this.dataset.say); };
    });
    $('#speak').onclick = function () { speak(this.dataset.text, this.dataset.lang); };
    $('#copyall').onclick = function () { copy([arabicText()].concat(meanings()).join('\n')); };
    $('#share').onclick = function () { shareWord(arabicText(), meanings().join(' · '), location.href); };
    var scale = function (delta) {
      var s = Math.min(1.6, Math.max(.8, (parseFloat(localStorage.getItem('textScale')) || 1) + delta));
      localStorage.setItem('textScale', s); document.documentElement.style.setProperty('--ts', s);
    };
    $('#smaller').onclick = function () { scale(-.1); };
    $('#bigger').onclick = function () { scale(.1); };
    $('#back').onclick = function (e) { if (history.length > 1 && document.referrer) { e.preventDefault(); history.back(); } };
  }

  // favorites and history page
  var list = $('#saved-list');
  if (list) {
    var tabs = $$('input[name=tab]');
    if (/tab=history/.test(location.search)) tabs[1].checked = true;
    var render = function () {
      var tab = $('input[name=tab]:checked').value, ids = store.get(tab === 'fav' ? 'fav' : 'viewed');
      $('#ptitle').textContent = tab === 'fav' ? 'Favorites' : 'History';
      $('#clear-hist').hidden = tab !== 'hist' || !ids.length;
      if (!ids.length) { list.innerHTML = '<p class="count" style="text-align:center">' + (tab === 'fav' ? 'No favorites yet. Tap the heart on a word to save it here.' : 'Your search history is empty.') + '</p>'; return; }
      fetch('/api/entries?ids=' + ids.join(',')).then(function (r) { return r.json(); }).then(function (es) {
        var by = {}; es.forEach(function (e) { by[e.id] = e; });
        list.innerHTML = ids.map(function (i) { return by[i] ? cardHtml(by[i]) : ''; }).join('');
        $$('.entry', list).forEach(function (c, n) { c.style.setProperty('--i', n); });
        wireCards(list);
      });
    };
    tabs.forEach(function (r) { r.onchange = render; });
    $('#clear-hist').onclick = function () { store.set('viewed', []); store.set('history', []); toast('History cleared'); render(); };
    render();
  }
})();
