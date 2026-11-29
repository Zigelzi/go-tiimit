// Attendance upload. An upload that fails before Tiumo answers it, such as
// one nginx refuses for its size or one cut off by a dropped connection,
// shows the red error banner instead of nothing. The banner comes ready-made
// from a <template> in the upload form, so its look and words stay in the
// templates and messages.go.
function showUploadError(event) {
  const status = event.detail.xhr ? event.detail.xhr.status : 0;
  const id = status === 413 ? "upload-error-too-big" : "upload-error-not-sent";
  const template = document.getElementById(id);
  const slot = document.getElementById("app-error");
  if (!template || !slot) return;
  slot.replaceChildren(template.content.cloneNode(true));
  // Wires up the banner's × (hx-on), which htmx does only for what it swaps.
  htmx.process(slot);
  scrollToBanner();
}
