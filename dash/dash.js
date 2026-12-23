// SubMaster user dashboard: copy, QR, chart ranges, language, theme, light/dark.
"use strict";
(function () {
  var d = document.documentElement;
  var dir = location.pathname.replace(/[^/]*$/, "");
  function put(k, v) { try { localStorage.setItem(k, v); } catch (e) {} }
  function cookie(k, v) { document.cookie = k + "=" + encodeURIComponent(v) + "; path=" + dir + "; max-age=31536000; samesite=lax"; }

  // copy (the clipboard API needs https; plain http falls back to a textarea)
  function copyText(text) {
    if (navigator.clipboard && window.isSecureContext) {
      return navigator.clipboard.writeText(text).then(function () { return true; }, function () { return fallback(text); });
    }
    return Promise.resolve(fallback(text));
  }
  function fallback(text) {
    var ta = document.createElement("textarea");
    ta.value = text; ta.setAttribute("readonly", "");
    ta.style.position = "fixed"; ta.style.top = "-1000px"; ta.style.opacity = "0";
    document.body.appendChild(ta);
    ta.select(); ta.setSelectionRange(0, text.length);
    var ok = false;
    try { ok = document.execCommand("copy"); } catch (e) {}
    document.body.removeChild(ta);
    return ok;
  }
  document.addEventListener("click", function (e) {
    var b = e.target.closest("[data-copy]");
    if (b) {
      copyText(b.getAttribute("data-copy")).then(function (ok) {
        if (!ok) { var f = document.getElementById("smdSub"); if (f) { f.focus(); f.select(); } return; }
        var lbl = b.querySelector("span") || b, old = lbl.textContent;
        if (b._t) clearTimeout(b._t); else b._old = old;
        lbl.textContent = b.getAttribute("data-done") || "✓"; b.classList.add("done");
        b._t = setTimeout(function () { lbl.textContent = b._old; b.classList.remove("done"); b._t = null; }, 1600);
      });
      return;
    }
    var q = e.target.closest("[data-qr]");
    if (q) { openQR(q.getAttribute("data-qr"), q.getAttribute("data-title")); return; }
    var t = e.target.closest(".tab[data-range]");
    if (t) {
      var r = t.getAttribute("data-range");
      document.querySelectorAll(".tab[data-range]").forEach(function (x) { var on = x === t; x.classList.toggle("on", on); x.setAttribute("aria-selected", on ? "true" : "false"); });
      document.querySelectorAll(".chart[data-range]").forEach(function (c) { c.hidden = c.getAttribute("data-range") !== r; });
      return;
    }
    if (e.target.closest(".modal-x") || e.target.id === "smdModal") closeQR();
  });

  // QR modal
  var modal = document.getElementById("smdModal");
  function openQR(which, title) {
    if (!modal) return;
    var box = modal.querySelector(".modal-qr");
    box.textContent = "";
    if (which === "sub") {
      var tpl = document.getElementById("smdQrSub");
      if (tpl) box.appendChild(tpl.content.cloneNode(true));
    } else {
      var img = new Image();
      img.alt = "QR"; img.className = "qr-img";
      img.src = location.pathname + "?format=qr&i=" + encodeURIComponent(which);
      box.appendChild(img);
    }
    modal.querySelector("h3").textContent = title || "QR";
    modal.hidden = false;
    modal.querySelector(".modal-x").focus();
  }
  function closeQR() { if (modal) modal.hidden = true; }
  document.addEventListener("keydown", function (e) { if (e.key === "Escape") closeQR(); });

  // language: remembered in this browser, the server renders the page in it
  var ls = document.getElementById("smdLang");
  if (ls) ls.addEventListener("change", function () {
    put("smd_lang", ls.value); cookie("smd_lang", ls.value);
    var u = new URL(location.href); u.searchParams.delete("lang"); location.href = u.toString();
  });

  // theme: switched in place (every theme is in the one stylesheet)
  var ts = document.getElementById("smdTheme");
  if (ts) {
    ts.value = d.getAttribute("data-theme");
    ts.addEventListener("change", function () {
      var o = ts.options[ts.selectedIndex];
      d.setAttribute("data-theme", o.value);
      d.setAttribute("data-layout", o.getAttribute("data-layout"));
      d.setAttribute("data-tmode", o.getAttribute("data-mode"));
      put("smd_theme", o.value); cookie("smd_theme", o.value);
    });
  }

  // light / dark (themes with one look hide the button)
  var mb = document.getElementById("smdMode");
  if (mb) mb.addEventListener("click", function () {
    var cur = d.getAttribute("data-mode") || (matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light");
    var next = cur === "dark" ? "light" : "dark";
    d.setAttribute("data-mode", next); put("smd_mode", next);
  });
})();
