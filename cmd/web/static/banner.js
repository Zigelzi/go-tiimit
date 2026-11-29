// Scrolls the page to the top when a red banner arrives after an action, so
// the organizer sees it even when they had scrolled down (milestone 07, S6).
// htmx 2 doesn't scroll for an out-of-band swap by itself, so this listens
// for the event htmx fires after one. An empty slot (an action that worked)
// doesn't scroll.
document.addEventListener("htmx:oobAfterSwap", (event) => {
  // detail.target is the element the swap matched; the slot on the page is
  // read afresh, since the swap replaced it.
  if (event.detail.target?.id !== "app-error") {
    return;
  }
  const slot = document.getElementById("app-error");
  if (!slot || slot.childElementCount === 0) {
    return;
  }
  scrollToBanner();
});

// scrollToBanner scrolls to the top of the page, where the red banner sits:
// smoothly, unless the phone asks for reduced motion. static/upload.js uses
// it too.
function scrollToBanner() {
  const reduceMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  window.scrollTo({ top: 0, behavior: reduceMotion ? "auto" : "smooth" });
}
