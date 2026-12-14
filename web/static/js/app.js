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

function cambiarCantidad(delta) {
  const input = document.getElementById('qty');
  if (!input) return;

  const maxAttr = parseInt(input.getAttribute('max'), 10);
  const max = Number.isFinite(maxAttr) && maxAttr >= 1 ? maxAttr : Infinity;
  const actual = parseInt(input.value, 10) || 1;
  const siguiente = Math.max(1, Math.min(max, actual + delta));
  input.value = siguiente;
}

async function addToCart(productId, qty = 1) {
  if (!getAccessToken()) {
    showToast('Inicia sesión para agregar productos al carrito', true);
    setTimeout(() => {
      window.location.href = '/login';
    }, 800);
    return;
  }

  const parsedQty = parseInt(qty, 10);
  const quantity = Number.isFinite(parsedQty) && parsedQty >= 1 ? parsedQty : 1;

  try {
    const res = await authFetch('/api/v1/cart/items', {
      method: 'POST',
      body: JSON.stringify({ product_id: Number(productId), quantity }),
    });

    if (!res.ok) {
      const msg = await readErrorMessage(res, 'No se pudo agregar al carrito');
      showToast(msg, true);
      return;
    }

    showToast('Producto agregado al carrito');
  } catch {
    showToast('Error de conexión al agregar al carrito', true);
  }
}

async function loadCart() {
  const container = document.getElementById('cart-container');
  if (!container) return;

  if (!getAccessToken()) {
    container.innerHTML =
      '<p class="text-gray-600">Debes <a href="/login" class="text-blue-600 underline">iniciar sesión</a> para ver tu carrito.</p>';
    return;
  }

  try {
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
  } catch {
    container.innerHTML = '<p class="text-red-600">Error de conexión al cargar el carrito.</p>';
    showToast('Error de conexión al cargar el carrito', true);
  }
}

async function updateCartItem(id, qty) {
  const quantity = parseInt(qty, 10);
  if (!Number.isFinite(quantity) || quantity <= 0) {
    await removeCartItem(id);
    return;
  }

  try {
    const res = await authFetch(`/api/v1/cart/items/${id}`, {
      method: 'PUT',
      body: JSON.stringify({ quantity }),
    });

    if (!res.ok) {
      const msg = await readErrorMessage(res, 'No se pudo actualizar la cantidad');
      showToast(msg, true);
      return;
    }

    await loadCart();
  } catch {
    showToast('Error de conexión al actualizar el carrito', true);
  }
}

async function removeCartItem(id) {
  try {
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
  } catch {
    showToast('Error de conexión al eliminar el producto', true);
  }
}

async function clearCart() {
  if (!getAccessToken()) {
    window.location.href = '/login';
    return;
  }
  if (!confirm('¿Seguro que deseas vaciar todo el carrito?')) {
    return;
  }

  try {
    const res = await authFetch('/api/v1/cart', {
      method: 'DELETE',
    });

    if (!res.ok) {
      const msg = await readErrorMessage(res, 'No se pudo vaciar el carrito');
      showToast(msg, true);
      return;
    }

    showToast('Carrito vaciado');
    await loadCart();
  } catch {
    showToast('Error de conexión al vaciar el carrito', true);
  }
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

  try {
    const res = await authFetch('/api/v1/orders', {
      method: 'POST',
      body: JSON.stringify({ shipping_address: address }),
    });

    if (!res.ok) {
      const msg = await readErrorMessage(res, 'No se pudo crear el pedido');
      showToast(msg, true);
      return;
    }

    if (input) input.value = '';
    showToast('Pedido creado correctamente');
    await Promise.all([loadCart(), loadOrders()]);
  } catch {
    showToast('Error de conexión al crear el pedido', true);
  }
}

async function loadOrders() {
  const container = document.getElementById('orders-container');
  if (!container) return;

  if (!getAccessToken()) {
    container.innerHTML = '<p class="text-gray-600">Inicia sesión para ver tus pedidos.</p>';
    return;
  }

  try {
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
        const isPending = order.status === 'pending';
        const canCancel = order.status === 'pending' || order.status === 'confirmed';
        const itemsList = items
          .map(
            (i) =>
              `<li class="text-sm text-gray-700">${escapeHtml(i.product_name)} x${i.quantity} — $${Number(i.unit_price).toFixed(2)}</li>`
          )
          .join('');

        const payControls = isPending
          ? `
            <select id="pay-method-${order.id}" class="border rounded px-2 py-1 text-sm bg-white">
              <option value="card">Tarjeta</option>
              <option value="transfer">Transferencia</option>
            </select>
            <button type="button" onclick="payOrder(${order.id})" class="px-3 py-1 text-sm bg-blue-600 text-white rounded hover:bg-blue-700">Pagar</button>
          `
          : '';

        const cancelBtn = canCancel
          ? `<button type="button" onclick="cancelOrder(${order.id})" class="px-3 py-1 text-sm bg-red-600 text-white rounded hover:bg-red-700">Cancelar</button>`
          : '';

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
            <div class="flex flex-wrap items-center gap-2">
              ${payControls}
              ${cancelBtn}
            </div>
          </div>
        `;
      })
      .join('');
  } catch {
    container.innerHTML = '<p class="text-red-600">Error de conexión al cargar los pedidos.</p>';
    showToast('Error de conexión al cargar los pedidos', true);
  }
}

async function payOrder(orderId) {
  if (!getAccessToken()) {
    window.location.href = '/login';
    return;
  }

  const select = document.getElementById(`pay-method-${orderId}`);
  const method = select ? select.value : 'card';
  if (method !== 'card' && method !== 'transfer') {
    showToast('Método de pago inválido', true);
    return;
  }

  try {
    const res = await authFetch('/api/v1/payments/checkout', {
      method: 'POST',
      body: JSON.stringify({ order_id: Number(orderId), method }),
    });

    if (!res.ok) {
      const msg = await readErrorMessage(res, 'No se pudo procesar el pago');
      showToast(msg, true);
      return;
    }

    showToast('Pago procesado correctamente');
    await loadOrders();
  } catch {
    showToast('Error de conexión al procesar el pago', true);
  }
}

async function cancelOrder(id) {
  try {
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
  } catch {
    showToast('Error de conexión al cancelar el pedido', true);
  }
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

  try {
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
  } catch {
    showToast('Error de conexión al crear el producto', true);
  }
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
