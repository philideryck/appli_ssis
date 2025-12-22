// Fonctions utilitaires globales
function formatDate(dateString) {
    if (!dateString) return '-';
    const date = new Date(dateString);
    return date.toLocaleDateString('fr-FR');
}

function formatDateTime(dateString) {
    if (!dateString) return '-';
    const date = new Date(dateString);
    return date.toLocaleString('fr-FR');
}

function showMessage(message, type = 'success') {
    const alertDiv = document.createElement('div');
    alertDiv.className = `alert alert-${type}`;
    alertDiv.style.position = 'fixed';
    alertDiv.style.top = '20px';
    alertDiv.style.right = '20px';
    alertDiv.style.padding = '1rem 2rem';
    alertDiv.style.borderRadius = '4px';
    alertDiv.style.zIndex = '10000';
    alertDiv.style.backgroundColor = type === 'success' ? '#27ae60' : '#e74c3c';
    alertDiv.style.color = 'white';
    alertDiv.textContent = message;
    
    document.body.appendChild(alertDiv);
    
    setTimeout(() => {
        alertDiv.remove();
    }, 3000);
}

// Gestion des erreurs API
function handleApiError(error) {
    console.error('Erreur API:', error);
    showMessage('Une erreur est survenue', 'error');
}
