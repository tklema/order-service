function getOrder() {
    const orderId = document.getElementById('orderId').value.trim();
    if (!orderId) {
        alert('Please enter an Order ID');
        return;
    }
    
    fetch(`/order/${orderId}`)
        .then(response => {
            if (!response.ok) {
                throw new Error('Order not found');
            }
            return response.json();
        })
        .then(order => {
            displayOrder(order);
        })
        .catch(error => {
            document.getElementById('result').innerHTML = `
                <div class="error">${error.message}</div>
            `;
        });
}

function displayOrder(order) {
    const resultDiv = document.getElementById('result');
    
    const date = new Date(order.date_created);
    const formattedDate = date.toLocaleString();
    
    let html = `
        <div class="order-section">
            <h3>Order Information</h3>
            <p><strong>Order UID:</strong> ${order.order_uid}</p>
            <p><strong>Track Number:</strong> ${order.track_number}</p>
            <p><strong>Entry:</strong> ${order.entry}</p>
            <p><strong>Date Created:</strong> ${formattedDate}</p>
            <p><strong>Customer ID:</strong> ${order.customer_id}</p>
            <p><strong>Delivery Service:</strong> ${order.delivery_service}</p>
        </div>
        
        <div class="order-section">
            <h3>Delivery Information</h3>
            <p><strong>Name:</strong> ${order.delivery.name}</p>
            <p><strong>Phone:</strong> ${order.delivery.phone}</p>
            <p><strong>Address:</strong> ${order.delivery.city}, ${order.delivery.address}</p>
            <p><strong>Region:</strong> ${order.delivery.region}</p>
            <p><strong>Email:</strong> ${order.delivery.email}</p>
        </div>
        
        <div class="order-section">
            <h3>Payment Information</h3>
            <p><strong>Transaction:</strong> ${order.payment.transaction}</p>
            <p><strong>Amount:</strong> $${order.payment.amount / 100}</p>
            <p><strong>Currency:</strong> ${order.payment.currency}</p>
            <p><strong>Provider:</strong> ${order.payment.provider}</p>
            <p><strong>Bank:</strong> ${order.payment.bank}</p>
        </div>
        
        <div class="order-section">
            <h3>Items (${order.items.length})</h3>
    `;
    
    order.items.forEach(item => {
        html += `
            <div class="item">
                <p><strong>Name:</strong> ${item.name}</p>
                <p><strong>Brand:</strong> ${item.brand}</p>
                <p><strong>Price:</strong> $${item.price / 100}</p>
                <p><strong>Quantity:</strong> ${item.total_price / item.price}</p>
                <p><strong>Status:</strong> ${item.status}</p>
            </div>
        `;
    });
    
    html += `</div>`;
    resultDiv.innerHTML = html;
}