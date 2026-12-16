// Applies the theme the reader chose before the page draws, so it never
// flashes. Without a choice the page follows the system.
(function () {
  let choice = null;
  try {
    choice = window.localStorage.getItem("faber.theme");
  } catch {
    // Storage can be refused, and the page then follows the system.
  }
  if (choice === "light" || choice === "dark") {
    document.documentElement.dataset.theme = choice;
  }
})();
