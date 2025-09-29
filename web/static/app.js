// Utilities
window.API_BASE = "http://localhost:8080/api/v1";

async function api(path, options={}) {
  const url = `${window.API_BASE}${path}`;
  const res = await fetch(url, {
    headers: { "Content-Type": "application/json" },
    ...options
  });

  let body = null;
  try { body = await res.json(); } catch(_) {}

  if (!res.ok) {
    throw new Error(body && body.error ? body.error : res.statusText);
  }

  return body;
}

function q(sel){ return document.querySelector(sel); }
function qa(sel){ return Array.from(document.querySelectorAll(sel)); }

// Home
const btnHealth = q("#btn-health");
if (btnHealth) {
  btnHealth.addEventListener("click", async () => {
    const out = q("#health-out");
    out.textContent = "Consultando...";
    try {
      const data = await api("/health");
      out.textContent = JSON.stringify(data, null, 2);
    } catch (err) {
      out.textContent = "Error: " + err.message;
    }
  });
}

// Products page
const btnLoadProducts = q("#btn-load-products");
if (btnLoadProducts) {
  btnLoadProducts.addEventListener("click", async () => {
    const tbody = q("#tbl-products tbody");
    tbody.innerHTML = "<tr><td colspan='5'>Cargando...</td></tr>";
    try {
      const items = await api("/products");
      tbody.innerHTML = "";
      items.forEach(p => {
        const tr = document.createElement("tr");
        tr.innerHTML = `<td>${p.id}</td><td>${p.sku}</td><td>${p.name}</td><td>${p.price}</td><td>${p.stock}</td>`;
        tbody.appendChild(tr);
      });
    } catch (err) {
      tbody.innerHTML = `<tr><td colspan='5'>Error: ${err.message}</td></tr>`;
    }
  });
}

const formCreate = q("#form-create-product");
if (formCreate) {
  formCreate.addEventListener("submit", async (e) => {
    e.preventDefault();
    const out = q("#create-out");
    out.textContent = "Enviando...";
    const form = new FormData(formCreate);
    const payload = {
      sku: form.get("sku"),
      name: form.get("name"),
      price: parseFloat(form.get("price")),
    };
    try {
      const created = await api("/products", {
        method: "POST",
        body: JSON.stringify(payload),
      });
      out.textContent = "Creado: " + JSON.stringify(created, null, 2);
    } catch (err) {
      out.textContent = "Error: " + err.message;
    }
  });
}

// Movements page
const formMovement = q("#form-movement");
if (formMovement) {
  formMovement.addEventListener("submit", async (e) => {
    e.preventDefault();
    const out = q("#movement-out");
    out.textContent = "Enviando...";
    const form = new FormData(formMovement);
    const payload = {
      product_id: form.get("product_id"),
      type: form.get("type"),
      qty: parseInt(form.get("qty"), 10),
    };
    try {
      const result = await api("/movements", {
        method: "POST",
        body: JSON.stringify(payload),
      });
      out.textContent = JSON.stringify(result, null, 2);
    } catch (err) {
      out.textContent = "Error: " + err.message;
    }
  });
}
