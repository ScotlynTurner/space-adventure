// TODO: Add browser-side behavior when needed (for example, fetching story choices).
// Keep database credentials and privileged operations on the Go server.

document.addEventListener("DOMContentLoaded", () => {
    document.querySelectorAll("[data-open-dialog]").forEach((button) => {
        button.addEventListener("click", () => {
            document.getElementById(button.dataset.openDialog)?.showModal();
        });
    });

    document.querySelector("[data-go-back]")?.addEventListener("click", (event) => {
        if (window.history.length > 1) {
            event.preventDefault();
            window.history.back();
        }
    });
});
