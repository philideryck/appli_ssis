// Gestion des équipements
let allEquipments = [];

function loadEquipments() {
    fetch('/api/equipments')
        .then(response => response.json())
        .then(data => {
            allEquipments = data || [];
            displayEquipments(allEquipments);
        })
        .catch(handleApiError);
}

function displayEquipments(equipments) {
    const tbody = document.getElementById('equipment-list');
    if (!equipments || equipments.length === 0) {
        tbody.innerHTML = '<tr><td colspan="7">Aucun équipement trouvé</td></tr>';
        return;
    }

    tbody.innerHTML = equipments.map(e => `
        <tr>
            <td>${e.serial_number}</td>
            <td>${e.type}</td>
            <td>${e.model || '-'}</td>
            <td>${e.location || '-'}</td>
            <td><span class="badge badge-${e.status}">${e.status}</span></td>
            <td>${formatDate(e.next_revision_date)}</td>
            <td>
                <button class="btn btn-small btn-secondary" onclick="editEquipment(${e.id})">Modifier</button>
                <button class="btn btn-small btn-danger" onclick="deleteEquipment(${e.id})">Supprimer</button>
            </td>
        </tr>
    `).join('');
}

function filterEquipments() {
    const search = document.getElementById('search').value.toLowerCase();
    const typeFilter = document.getElementById('type-filter').value;
    const statusFilter = document.getElementById('status-filter').value;

    const filtered = allEquipments.filter(e => {
        const matchSearch = !search || 
            e.serial_number.toLowerCase().includes(search) ||
            (e.type && e.type.toLowerCase().includes(search)) ||
            (e.model && e.model.toLowerCase().includes(search));
        const matchType = !typeFilter || e.type === typeFilter;
        const matchStatus = !statusFilter || e.status === statusFilter;
        return matchSearch && matchType && matchStatus;
    });

    displayEquipments(filtered);
}

function showAddForm() {
    document.getElementById('equipment-form').style.display = 'block';
    document.getElementById('form-title').textContent = 'Nouvel équipement';
    document.getElementById('equipmentForm').reset();
    document.getElementById('equipment-id').value = '';
}

function closeForm() {
    document.getElementById('equipment-form').style.display = 'none';
}

function saveEquipment(event) {
    event.preventDefault();
    
    const id = document.getElementById('equipment-id').value;
    const data = {
        serial_number: document.getElementById('serial-number').value,
        type: document.getElementById('type').value,
        model: document.getElementById('model').value,
        location: document.getElementById('location').value,
        purchase_date: document.getElementById('purchase-date').value,
        status: document.getElementById('status').value,
        next_revision_date: document.getElementById('next-revision-date').value,
        revision_frequency_days: parseInt(document.getElementById('revision-frequency').value)
    };

    const url = id ? `/api/equipments?id=${id}` : '/api/equipments';
    const method = id ? 'PUT' : 'POST';

    fetch(url, {
        method: method,
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data)
    })
    .then(response => response.json())
    .then(() => {
        showMessage(id ? 'Équipement mis à jour' : 'Équipement créé');
        closeForm();
        loadEquipments();
    })
    .catch(handleApiError);
}

function editEquipment(id) {
    const equipment = allEquipments.find(e => e.id === id);
    if (!equipment) return;

    document.getElementById('equipment-id').value = equipment.id;
    document.getElementById('serial-number').value = equipment.serial_number;
    document.getElementById('type').value = equipment.type;
    document.getElementById('model').value = equipment.model || '';
    document.getElementById('location').value = equipment.location || '';
    document.getElementById('purchase-date').value = equipment.purchase_date ? equipment.purchase_date.split('T')[0] : '';
    document.getElementById('status').value = equipment.status;
    document.getElementById('next-revision-date').value = equipment.next_revision_date ? equipment.next_revision_date.split('T')[0] : '';
    document.getElementById('revision-frequency').value = equipment.revision_frequency_days;

    document.getElementById('form-title').textContent = 'Modifier l\'équipement';
    document.getElementById('equipment-form').style.display = 'block';
}

function deleteEquipment(id) {
    if (!confirm('Êtes-vous sûr de vouloir supprimer cet équipement ?')) return;

    fetch(`/api/equipments?id=${id}`, { method: 'DELETE' })
        .then(() => {
            showMessage('Équipement supprimé');
            loadEquipments();
        })
        .catch(handleApiError);
}

// Charger les équipements au démarrage
document.addEventListener('DOMContentLoaded', loadEquipments);
