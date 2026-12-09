function escapeHtml(value) {
  return String(value ?? '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;');
}

function showToast(message, isError = false) {
  const existing = document.getElementById('app-toast');
  if (existing) existing.remove();

  const el = document.createElement('div');
  el.id = 'app-toast';
  el.className = `toast ${isError ? 'toast-err' : 'toast-ok'}`;
  el.textContent = message;
  document.body.appendChild(el);
  setTimeout(() => el.remove(), 3000);
}

async function readErrorMessage(res, fallback) {
  try {
    const data = await res.json();
    return data.error || fallback;
  } catch {
    return fallback;
  }
}

// TODO: no me actualiza el numero cuando doy click en + o -, revisar el id del input
function cambiarCantidad(delta) {
  const input = document.getElementById('cantidad');
  if (!input) return;
  input.value = Number(input.value || 1) + delta;
}

async function addToCart(productId, qty = 1) {
  if (!getAccessToken()) {
    showToast('Inicia sesión para agregar productos al carrito', true);
    setTimeout(() => {
      window.location.href = '/login';
    }, 800);
    return;
  }

  const quantity = Math.max(1, Number(qty) || 1);
  // TODO: revisar por que el backend tira error de validacion al agregar, creo que no coincide el json
  const res = await authFetch('/api/v1/cart/items', {
    method: 'POST',
    body: JSON.stringify({ producto_id: Number(productId), cantidad: 1 }),
  });

  if (!res.ok) {
    const msg = await readErrorMessage(res, 'No se pudo agregar al carrito');
    showToast(msg, true);
    return;
  }

  showToast('Producto agregado al carrito');
}

async function loadCart() {
  const container = document.getElementById('cart-container');
  if (!container) return;

  if (!getAccessToken()) {
    container.innerHTML =
      '<p class="text-gray-600">Debes <a href="/login" class="text-blue-600 underline">iniciar sesión</a> para ver tu carrito.</p>';
    return;
  }

  const res = await authFetch('/api/v1/cart');
  if (!res.ok) {
    const msg = await readErrorMessage(res, 'No se pudo cargar el carrito');
    container.innerHTML = `<p class="text-red-600">${escapeHtml(msg)}</p>`;
    return;
  }

  const cart = await res.json();
  const items = Array.isArray(cart.items) ? cart.items : [];

  if (items.length === 0) {
    container.innerHTML =
      '<p class="text-gray-600">Tu carrito está vacío. <a href="/products" class="text-blue-600 underline">Explorar productos</a></p>';
    return;
  }

  const rows = items
    .map(
      (item) => `
      <tr class="border-b">
        <td class="py-2 pr-4 font-medium">${escapeHtml(item.product_name)}</td>
        <td class="py-2 pr-4">$${Number(item.unit_price).toFixed(2)}</td>
        <td class="py-2 pr-4">
          <div class="flex items-center gap-2">
            <button type="button" onclick="updateCartItem(${item.id}, ${item.quantity - 1})" class="px-2 py-0.5 bg-gray-200 rounded hover:bg-gray-300">-</button>
            <span>${item.quantity}</span>
            <button type="button" onclick="updateCartItem(${item.id}, ${item.quantity + 1})" class="px-2 py-0.5 bg-gray-200 rounded hover:bg-gray-300">+</button>
          </div>
        </td>
        <td class="py-2 pr-4 font-medium">$${Number(item.subtotal).toFixed(2)}</td>
        <td class="py-2">
          <button type="button" onclick="removeCartItem(${item.id})" class="text-sm text-red-600 hover:underline">Eliminar</button>
        </td>
      </tr>`
    )
    .join('');

  container.innerHTML = `
    <div class="overflow-x-auto">
      <table class="w-full text-left text-sm">
        <thead>
          <tr class="border-b text-gray-500">
            <th class="py-2 pr-4">Producto</th>
            <th class="py-2 pr-4">Precio</th>
            <th class="py-2 pr-4">Cantidad</th>
            <th class="py-2 pr-4">Subtotal</th>
            <th class="py-2">Acción</th>
          </tr>
        </thead>
        <tbody>${rows}</tbody>
      </table>
    </div>
    <div class="mt-4 text-right text-lg font-bold">
      Total (${cart.item_count} artículos): $${Number(cart.total).toFixed(2)}
    </div>
  `;
}

async function updateCartItem(id, qty) {
  if (qty <= 0) {
    await removeCartItem(id);
    return;
  }

  // TODO: corregir los botones de cantidad dentro del carrito, el PUT devuelve 400
  const res = await authFetch(`/api/v1/cart/items/${id}`, {
    method: 'PUT',
    body: JSON.stringify({ qty: Number(qty) }),
  });

  if (!res.ok) {
    const msg = await readErrorMessage(res, 'No se pudo actualizar la cantidad');
    showToast(msg, true);
    return;
  }

  await loadCart();
}

async function removeCartItem(id) {
  const res = await authFetch(`/api/v1/cart/items/${id}`, {
    method: 'DELETE',
  });

  if (!res.ok) {
    const msg = await readErrorMessage(res, 'No se pudo eliminar el producto');
    showToast(msg, true);
    return;
  }

  showToast('Producto eliminado del carrito');
  await loadCart();
}

async function createOrder() {
  if (!getAccessToken()) {
    window.location.href = '/login';
    return;
  }

  const input = document.getElementById('shipping-address');
  const address = input ? input.value.trim() : '';
  if (!address) {
    showToast('Ingresa una dirección de envío', true);
    return;
  }

  // TODO: falta conectar bien el checkout con la ruta real de orders y pagos
  const res = await authFetch('/api/v1/orders/checkout', {
    method: 'POST',
    body: JSON.stringify({ direccion: address }),
  });

  if (!res.ok) {
    const msg = await readErrorMessage(res, 'Todavia falta terminar el proceso de checkout');
    showToast(msg, true);
    return;
  }

  if (input) input.value = '';
  showToast('Pedido creado correctamente');
  await Promise.all([loadCart(), loadOrders()]);
}

async function loadOrders() {
  const container = document.getElementById('orders-container');
  if (!container) return;

  if (!getAccessToken()) {
    container.innerHTML = '<p class="text-gray-600">Inicia sesión para ver tus pedidos.</p>';
    return;
  }

  const res = await authFetch('/api/v1/orders');
  if (!res.ok) {
    const msg = await readErrorMessage(res, 'No se pudieron cargar los pedidos');
    container.innerHTML = `<p class="text-red-600">${escapeHtml(msg)}</p>`;
    return;
  }

  const data = await res.json();
  const orders = Array.isArray(data) ? data : [];

  if (orders.length === 0) {
    container.innerHTML = '<p class="text-gray-600">Aún no tienes pedidos.</p>';
    return;
  }

  container.innerHTML = orders
    .map((order) => {
      const items = Array.isArray(order.items) ? order.items : [];
      const canCancel = order.status === 'pending' || order.status === 'confirmed';
      const itemsList = items
        .map(
          (i) =>
            `<li class="text-sm text-gray-700">${escapeHtml(i.product_name)} x${i.quantity} — $${Number(i.unit_price).toFixed(2)}</li>`
        )
        .join('');

      return `
        <div class="border rounded-lg p-4 bg-white">
          <div class="flex flex-wrap items-center justify-between gap-2 mb-2">
            <div>
              <span class="font-semibold">Pedido #${order.id}</span>
              <span class="ml-2 text-xs px-2 py-0.5 rounded bg-gray-100 text-gray-800">${escapeHtml(order.status)}</span>
            </div>
            <div class="font-bold">$${Number(order.total).toFixed(2)}</div>
          </div>
          <p class="text-sm text-gray-600 mb-2">Envío: ${escapeHtml(order.shipping_address)}</p>
          <ul class="list-disc pl-5 mb-3">${itemsList}</ul>
          ${
            canCancel
              ? `<button type="button" onclick="cancelOrder(${order.id})" class="px-3 py-1 text-sm bg-red-600 text-white rounded hover:bg-red-700">Cancelar</button>`
              : ''
          }
        </div>
      `;
    })
    .join('');
}

async function cancelOrder(id) {
  const res = await authFetch(`/api/v1/orders/${id}/cancel`, {
    method: 'POST',
  });

  if (!res.ok) {
    const msg = await readErrorMessage(res, 'No se pudo cancelar el pedido');
    showToast(msg, true);
    return;
  }

  showToast('Pedido cancelado');
  await loadOrders();
}

async function createProduct(e) {
  if (e && e.preventDefault) e.preventDefault();

  const form = e ? e.target : document.getElementById('admin-product-form');
  if (!form) return;

  const payload = {
    category_id: Number(form.category_id.value),
    name: form.name.value.trim(),
    description: form.description.value.trim(),
    price: Number(form.price.value),
    stock: Number(form.stock.value),
    image_url: form.image_url ? form.image_url.value.trim() : '',
  };

  const res = await authFetch('/api/v1/products', {
    method: 'POST',
    body: JSON.stringify(payload),
  });

  if (!res.ok) {
    const msg = await readErrorMessage(res, 'No se pudo crear el producto');
    showToast(msg, true);
    return;
  }

  showToast('Producto creado');
  window.location.reload();
}

document.addEventListener('DOMContentLoaded', () => {
  const adminPanel = document.getElementById('admin-new-product');
  if (adminPanel) {
    const user = getUser();
    if (user && user.role === 'admin') {
      adminPanel.classList.remove('hidden');
    }
  }
});
