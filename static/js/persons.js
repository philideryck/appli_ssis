// Gestion des personnes
let allPersons = [];

function loadPersons() {
    fetch('/api/persons')
        .then(response => response.json())
        .then(data => {
            allPersons = data || [];
            displayPersons(allPersons);
        })
        .catch(handleApiError);
}

function displayPersons(persons) {
    const tbody = document.getElementById('person-list');
    if (!persons || persons.length === 0) {
        tbody.innerHTML = '<tr><td colspan="7">Aucune personne trouvée</td></tr>';
        return;
    }

    tbody.innerHTML = persons.map(p => `
        <tr>
            <td>${p.last_name}</td>
            <td>${p.first_name}</td>
            <td>${p.email || '-'}</td>
            <td>${p.phone || '-'}</td>
            <td>${p.role || '-'}</td>
            <td>${p.active ? '<span class="badge badge-operational">Actif</span>' : '<span class="badge badge-out-of-service">Inactif</span>'}</td>
            <td>
                <button class="btn btn-small btn-secondary">Modifier</button>
            </td>
        </tr>
    `).join('');
}

function showAddPersonForm() {
    document.getElementById('person-form').style.display = 'block';
    document.getElementById('personForm').reset();
}

function closePersonForm() {
    document.getElementById('person-form').style.display = 'none';
}

function savePerson(event) {
    event.preventDefault();
    
    const data = {
        first_name: document.getElementById('first-name').value,
        last_name: document.getElementById('last-name').value,
        email: document.getElementById('email').value,
        phone: document.getElementById('phone').value,
        role: document.getElementById('role').value,
        active: document.getElementById('active').checked
    };

    fetch('/api/persons', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data)
    })
    .then(response => response.json())
    .then(() => {
        showMessage('Personne ajoutée');
        closePersonForm();
        loadPersons();
    })
    .catch(handleApiError);
}

document.addEventListener('DOMContentLoaded', loadPersons);
