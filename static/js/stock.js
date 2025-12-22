// Gestion du stock
let allStockItems = [];

function loadStock() {
    fetch('/api/stock')
        .then(response => response.json())
        .then(data => {
            allStockItems = data || [];
            displayStock(allStockItems);
            checkLowStock();
        })
        .catch(handleApiError);
}

function displayStock(items) {
    const tbody = document.getElementById('stock-list');
    if (!items || items.length === 0) {
        tbody.innerHTML = '<tr><td colspan="7">Aucun article trouvé</td></tr>';
        return;
    }

    tbody.innerHTML = items.map(item => {
        const isLow = item.quantity <= item.min_threshold;
        const rowClass = isLow ? 'style="background-color: #fff3cd;"' : '';
        return `
        <tr ${rowClass}>
            <td>${item.name}</td>
            <td>${item.category || '-'}</td>
            <td>${item.quantity}</td>
            <td>${item.unit || '-'}</td>
            <td>${item.min_threshold || '-'}</td>
            <td>${item.location || '-'}</td>
            <td>
                <button class="btn btn-small btn-primary" onclick="addStockMovement(${item.id}, 'in')">+ Entrée</button>
                <button class="btn btn-small btn-secondary" onclick="addStockMovement(${item.id}, 'out')">- Sortie</button>
            </td>
        </tr>
    `}).join('');
}

function checkLowStock() {
    const lowStockItems = allStockItems.filter(item => item.quantity <= item.min_threshold);
    if (lowStockItems.length > 0) {
        document.getElementById('low-stock-alert').style.display = 'block';
        document.getElementById('low-stock-count').textContent = lowStockItems.length;
    } else {
        document.getElementById('low-stock-alert').style.display = 'none';
    }
}

function showAddStockForm() {
    document.getElementById('stock-form').style.display = 'block';
    document.getElementById('stockForm').reset();
}

function closeStockForm() {
    document.getElementById('stock-form').style.display = 'none';
}

function saveStock(event) {
    event.preventDefault();
    
    const data = {
        name: document.getElementById('name').value,
        category: document.getElementById('category').value,
        quantity: parseInt(document.getElementById('quantity').value),
        unit: document.getElementById('unit').value,
        min_threshold: parseInt(document.getElementById('min-threshold').value),
        location: document.getElementById('location').value
    };

    fetch('/api/stock', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data)
    })
    .then(response => response.json())
    .then(() => {
        showMessage('Article ajouté');
        closeStockForm();
        loadStock();
    })
    .catch(handleApiError);
}

function addStockMovement(itemId, movementType) {
    const quantity = prompt(`Entrez la quantité (${movementType === 'in' ? 'entrée' : 'sortie'}):`);
    if (!quantity || isNaN(quantity) || quantity <= 0) return;

    const data = {
        item_id: itemId,
        movement_type: movementType,
        quantity: parseInt(quantity),
        notes: '',
        user_id: 1 // TODO: utiliser l'utilisateur connecté
    };

    fetch('/api/stock/movements', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data)
    })
    .then(response => response.json())
    .then(() => {
        showMessage('Mouvement enregistré');
        loadStock();
    })
    .catch(handleApiError);
}

document.addEventListener('DOMContentLoaded', loadStock);
