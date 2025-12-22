// Gestion des mouvements
let allMovements = [];
let availableEquipments = [];

function loadMovements() {
    fetch('/api/movements')
        .then(response => response.json())
        .then(data => {
            allMovements = data || [];
            displayMovements(allMovements);
        })
        .catch(handleApiError);
}

function loadEquipmentsForDropdown() {
    fetch('/api/equipments')
        .then(response => response.json())
        .then(data => {
            availableEquipments = data || [];
            const select = document.getElementById('equipment-id');
            select.innerHTML = '<option value="">Sélectionner un équipement</option>' +
                availableEquipments.map(e => 
                    `<option value="${e.id}">${e.serial_number} - ${e.type}</option>`
                ).join('');
        })
        .catch(handleApiError);
}

function displayMovements(movements) {
    const tbody = document.getElementById('movement-list');
    if (!movements || movements.length === 0) {
        tbody.innerHTML = '<tr><td colspan="7">Aucun mouvement trouvé</td></tr>';
        return;
    }

    tbody.innerHTML = movements.map(m => `
        <tr>
            <td>${formatDateTime(m.date)}</td>
            <td>${m.serial_number || '-'}</td>
            <td>${m.equipment_type || '-'}</td>
            <td>${m.movement_type}</td>
            <td>${m.from_location || '-'}</td>
            <td>${m.to_location || '-'}</td>
            <td>${m.notes || '-'}</td>
        </tr>
    `).join('');
}

function showAddMovementForm() {
    document.getElementById('movement-form').style.display = 'block';
    document.getElementById('movementForm').reset();
    loadEquipmentsForDropdown();
}

function closeMovementForm() {
    document.getElementById('movement-form').style.display = 'none';
}

function saveMovement(event) {
    event.preventDefault();
    
    const data = {
        equipment_id: parseInt(document.getElementById('equipment-id').value),
        movement_type: document.getElementById('movement-type').value,
        from_location: document.getElementById('from-location').value,
        to_location: document.getElementById('to-location').value,
        notes: document.getElementById('notes').value,
        user_id: 1 // TODO: utiliser l'utilisateur connecté
    };

    fetch('/api/movements', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data)
    })
    .then(response => response.json())
    .then(() => {
        showMessage('Mouvement enregistré');
        closeMovementForm();
        loadMovements();
    })
    .catch(handleApiError);
}

function filterMovements() {
    const typeFilter = document.getElementById('movement-type-filter').value;
    
    if (!typeFilter) {
        loadMovements();
        return;
    }

    fetch(`/api/movements?type=${typeFilter}`)
        .then(response => response.json())
        .then(data => {
            allMovements = data || [];
            displayMovements(allMovements);
        })
        .catch(handleApiError);
}

document.addEventListener('DOMContentLoaded', () => {
    loadMovements();
    loadEquipmentsForDropdown();
});
