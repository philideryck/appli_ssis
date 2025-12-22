// Gestion des cours
let allCourses = [];

function loadCourses() {
    fetch('/api/courses')
        .then(response => response.json())
        .then(data => {
            allCourses = data || [];
            displayCourses(allCourses);
        })
        .catch(handleApiError);
}

function displayCourses(courses) {
    const tbody = document.getElementById('course-list');
    if (!courses || courses.length === 0) {
        tbody.innerHTML = '<tr><td colspan="5">Aucun cours trouvé</td></tr>';
        return;
    }

    tbody.innerHTML = courses.map(c => `
        <tr>
            <td>${c.title}</td>
            <td>${c.type || '-'}</td>
            <td>${c.duration_hours}h</td>
            <td>${c.description || '-'}</td>
            <td>
                <button class="btn btn-small btn-primary" onclick="planSession(${c.id})">Planifier</button>
            </td>
        </tr>
    `).join('');
}

function showAddCourseForm() {
    document.getElementById('course-form').style.display = 'block';
    document.getElementById('courseForm').reset();
}

function closeCourseForm() {
    document.getElementById('course-form').style.display = 'none';
}

function saveCourse(event) {
    event.preventDefault();
    
    const data = {
        title: document.getElementById('title').value,
        description: document.getElementById('description').value,
        duration_hours: parseFloat(document.getElementById('duration-hours').value),
        type: document.getElementById('type').value,
        prerequisites: document.getElementById('prerequisites').value
    };

    fetch('/api/courses', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data)
    })
    .then(response => response.json())
    .then(() => {
        showMessage('Cours créé');
        closeCourseForm();
        loadCourses();
    })
    .catch(handleApiError);
}

function planSession(courseId) {
    window.location.href = `/courses/planning?course=${courseId}`;
}

document.addEventListener('DOMContentLoaded', loadCourses);
