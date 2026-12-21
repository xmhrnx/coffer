const button = document.querySelector("button");
button.addEventListener("click", () => {
  const open = document.body.classList.toggle("open");
  button.setAttribute("aria-pressed", String(open));
  button.textContent = open ? "Lock demo vault" : "Unlock demo vault";
  document.querySelector("#inside small").textContent = open
    ? "DEMO · UNLOCKED"
    : "DEMO · LOCKED";
});
