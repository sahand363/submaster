// SubMaster dashboard: theme and light/dark before the first paint.
"use strict";
(function () {
  var d = document.documentElement;
  function get(k) { try { return localStorage.getItem(k) || ""; } catch (e) { return ""; } }
  var m = get("smd_mode");
  if (m === "light" || m === "dark") d.setAttribute("data-mode", m);
  var q = /[?&]theme=/.test(location.search);
  var th = get("smd_theme");
  if (!q && th && d.getAttribute("data-pick") === "1" && th !== d.getAttribute("data-theme")) {
    (d.getAttribute("data-themes") || "").split(",").forEach(function (x) {
      var p = x.split(":");
      if (p[0] === th) { d.setAttribute("data-theme", p[0]); d.setAttribute("data-layout", p[1]); d.setAttribute("data-tmode", p[2]); }
    });
  }
})();
