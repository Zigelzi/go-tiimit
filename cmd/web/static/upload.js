// Attendance upload. An upload that fails before Tiumo answers it, such as
// one nginx refuses for its size or one cut off by a dropped connection,
// shows the red error banner instead of nothing.
function showUploadError(event) {
  const status = event.detail.xhr ? event.detail.xhr.status : 0;
  const message =
    status === 413
      ? "The file is too big to be a MyClub report."
      : "The upload didn't go through. Check the connection and pick the file again.";
  const slot = document.getElementById("app-error");
  if (!slot) return;
  const banner = document.createElement("p");
  banner.className = "bg-flag-700 py-2 rounded text-white";
  banner.textContent = message;
  slot.replaceChildren(banner);
}
