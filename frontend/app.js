async function loadOrder() {
  const id = document.getElementById("orderId").value;
  const res = await fetch("/api/order/" + encodeURIComponent(id));

  const resultEl = document.getElementById("result");
  if (!res.ok) {
    resultEl.textContent = "Order not found";
    return;
  }

  const order = await res.json();
  resultEl.textContent = JSON.stringify(order, null, 2);
}
