// Gestion du planning des sessions
let allSessions = [];
let availableCourses = [];
let availableInstructors = [];

function loadSessions() {
    fetch('/api/sessions')
        .then(response => response.json())
        .then(data => {
            allSessions = data || [];
            displaySessions(allSessions);
        })
        .catch(handleApiError);
}

function loadCoursesForDropdown() {
    fetch('/api/courses')
        .then(response => response.json())
        .then(data => {
            availableCourses = data || [];
            const select = document.getElementById('course-id');
            select.innerHTML = '<option value="">Sélectionner un cours</option>' +
                availableCourses.map(c => 
                    `<option value="${c.id}">${c.title}</option>`
                ).join('');
        })
        .catch(handleApiError);
}

function loadInstructorsForDropdown() {
    fetch('/api/persons')
        .then(response => response.json())
        .then(data => {
            availableInstructors = (data || []).filter(p => p.role === 'instructeur');
            const select = document.getElementById('instructor-id');
            select.innerHTML = '<option value="">Sélectionner un instructeur</option>' +
                availableInstructors.map(i => 
                    `<option value="${i.id}">${i.first_name} ${i.last_name}</option>`
                ).join('');
        })
        .catch(handleApiError);
}

function displaySessions(sessions) {
    const tbody = document.getElementById('session-list');
    if (!sessions || sessions.length === 0) {
        tbody.innerHTML = '<tr><td colspan="6">Aucune session trouvée</td></tr>';
        return;
    }

    tbody.innerHTML = sessions.map(s => `
        <tr>
            <td>${formatDate(s.date)}</td>
            <td>${s.start_time || '-'}</td>
            <td>${s.course_title || '-'}</td>
            <td>${s.location || '-'}</td>
            <td>${s.max_participants || '-'}</td>
            <td>
                <button class="btn btn-small btn-primary">Participants</button>
            </td>
        </tr>
    `).join('');
}

function showAddSessionForm() {
    document.getElementById('session-form').style.display = 'block';
    document.getElementById('sessionForm').reset();
    loadCoursesForDropdown();
    loadInstructorsForDropdown();
}

function closeSessionForm() {
    document.getElementById('session-form').style.display = 'none';
}

function saveSession(event) {
    event.preventDefault();
    
    const data = {
        course_id: parseInt(document.getElementById('course-id').value),
        date: document.getElementById('date').value,
        start_time: document.getElementById('start-time').value,
        location: document.getElementById('location').value,
        instructor_id: parseInt(document.getElementById('instructor-id').value) || null,
        max_participants: parseInt(document.getElementById('max-participants').value)
    };

    fetch('/api/sessions', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data)
    })
    .then(response => response.json())
    .then(() => {
        showMessage('Session planifiée');
        closeSessionForm();
        loadSessions();
    })
    .catch(handleApiError);
}

document.addEventListener('DOMContentLoaded', () => {
    loadSessions();
    loadCoursesForDropdown();
    loadInstructorsForDropdown();
});
