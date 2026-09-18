const yearInputs = [
    document.getElementById('creation-date-min'),
    document.getElementById('creation-date-max'),
    document.getElementById('first-album-min'),
    document.getElementById('first-album-max'),
];

let cards = document.querySelectorAll('.card');
const cardsContainer = document.querySelector('main');

async function refreshCards() {
    const params = new URLSearchParams(new FormData(document.querySelector('.search-form')));
    const response = await fetch(`/cards?${params}`);
    if (!response.ok) return;

    cardsContainer.innerHTML = await response.text();
    cards = cardsContainer.querySelectorAll('.card');
    updateYearMatches();
    history.replaceState(null, '', `/?${params}`);
}

function updateYearMatches() {
    const [creationDateMin, creationDateMax, firstAlbumMin, firstAlbumMax] = yearInputs.map(input => input.valueAsNumber);
    const hasYearFilter = yearInputs.some(input => input.value !== '');

    cardsContainer.classList.toggle('has-year-filter', hasYearFilter);

    cards.forEach(card => {
        const creationYear = Number(card.dataset.year);
        const firstAlbumYear = Number(card.dataset.firstAlbum.split('-').at(-1));
        const matches =
        (!Number.isFinite(creationDateMin) || creationYear >= creationDateMin) &&
        (!Number.isFinite(creationDateMax) || creationYear <= creationDateMax) &&
        (!Number.isFinite(firstAlbumMin) || firstAlbumYear >= firstAlbumMin) &&
        (!Number.isFinite(firstAlbumMax) || firstAlbumYear <= firstAlbumMax);

        card.classList.toggle('is-matched', hasYearFilter && matches);
    });
}

yearInputs.forEach(input => input.addEventListener('input', updateYearMatches));

document.querySelector('.search-form').addEventListener('submit', event => {
    event.preventDefault();
    refreshCards();
});

document.querySelectorAll('input[name="members"], input[name="location"], input[name="location-group"]').forEach(input => {
    input.addEventListener('change', refreshCards);
});
