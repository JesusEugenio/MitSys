// Muestra en pantalla los mensajes de error devueltos por el servidor en peticiones HTMX.
document.addEventListener("htmx:responseError", function (evt) {
    var box = document.getElementById("error-box");
    if (!box) return;
    box.textContent = evt.detail.xhr.responseText || "Ocurrió un error al procesar la solicitud.";
    box.classList.add("visible");
});

document.addEventListener("htmx:beforeRequest", function () {
    var box = document.getElementById("error-box");
    if (!box) return;
    box.textContent = "";
    box.classList.remove("visible");
});
