// Bottom sheets: a <dialog data-sheet> opened as a modal by a button with
// data-sheet-open set to the dialog's id. Its × button closes it through a
// form with method="dialog", and the phone's back gesture closes a modal
// dialog by itself. This script adds the opening and the tap outside.

// Where the last press started. A drag from inside the sheet that ends
// outside it is reported as a click on the dialog, so the press has to have
// started outside too.
let pressedOn = null;
document.addEventListener("pointerdown", (event) => {
  pressedOn = event.target;
});

document.addEventListener("click", (event) => {
  const opener = event.target.closest("[data-sheet-open]");
  if (opener) {
    document.getElementById(opener.dataset.sheetOpen)?.showModal();
    return;
  }
  // The sheet's content fills the dialog, so a tap that lands on the dialog
  // itself is on the backdrop around it.
  if (event.target.matches("dialog[data-sheet]") && pressedOn === event.target) {
    event.target.close();
  }
});
