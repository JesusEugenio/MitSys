/*
Clona una fila de producto vacia cuando en el formulario de ventas
se quieren añadir mas de un solo producto

*/

function addProductRow() {
    var list = document.getElementById("products-list");
    var firstRow = list.querySelector(".product-row");
    var newRow = firstRow.cloneNode(true);
    newRow.querySelector("select").value = "";
    newRow.querySelector("input").value = "";
    list.appendChild(newRow);
}
