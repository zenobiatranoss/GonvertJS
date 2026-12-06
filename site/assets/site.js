// small helpers for the site: highlight code, copy buttons, mobile menu, theme.
// the pages read fine without any of it.
(function () {
  "use strict";

  var blocks = document.querySelectorAll("pre > code");

  for (var i = 0; i < blocks.length; i++) {
    var code = blocks[i];
    var pre = code.parentNode;
    var lang = (code.className.match(/language-(\w+)/) || [])[1] || "";
    var text = code.textContent;

    if (window.go2jsHighlight && (lang === "go" || lang === "js" || lang === "javascript")) {
      code.innerHTML = window.go2jsHighlight(text, lang === "go" ? "go" : "js");
    }

    var btn = document.createElement("button");
    btn.type = "button";
    btn.className = "copy";
    btn.textContent = "Copy";
    btn.addEventListener("click", copyHandler(btn, text));
    pre.appendChild(btn);
  }

  function copyHandler(btn, text) {
    return function () {
      // no clipboard api (http, old browsers): just do nothing
      if (!navigator.clipboard || !navigator.clipboard.writeText) return;

      navigator.clipboard.writeText(text).then(function () {
        btn.textContent = "Copied";
        setTimeout(function () { btn.textContent = "Copy"; }, 1400);
      }, function () {});
    };
  }

  var menu = document.querySelector(".menu-toggle");
  if (menu) {
    menu.addEventListener("click", function () {
      document.body.classList.toggle("menu-open");
    });
  }

  var themeBtn = document.querySelector(".theme-toggle");
  if (themeBtn) {
    themeBtn.addEventListener("click", function () {
      var now = document.documentElement.getAttribute("data-theme");
      var next = now === "dark" ? "light" : "dark";
      document.documentElement.setAttribute("data-theme", next);

      // private mode can throw here, not worth caring about
      try { localStorage.setItem("gonvertjs-theme", next); } catch (e) {}
    });
  }
})();
