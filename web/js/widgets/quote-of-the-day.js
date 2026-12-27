export function mount(element, config) {
    element.innerHTML = `
        <div class="qotd">
            <div class="qotd-header">Quote of the Day</div>
            <div class="qotd-main">
                <div class="qotd-quote"></div>
                <div class="qotd-author">
            </div>
            <div class="qotd-image-container"></div>
        </div>
`;

    const title = element.querySelector(".todo-title");
    const stale = element.querySelector(".todo-stale");
    const qotd = element.querySelector('.qotd');
    const quote = element.querySelector('.qotd-quote');
    const author = element.querySelector('.qotd-author');
    const image = element.querySelector('.qotd-image-container');

    getQuoteOfTheDay();

    function renderQuote(q) {
        quote.textContent = q.quoted;
        author.textContent = `— ${q.author}`;

        const img = document.createElement('img');
        img.className = 'qotd-image';
        img.src = `data:image/jpeg;base64,${q.image}`;
        image.appendChild(img);
    }

    async function getQuoteOfTheDay() {
        try {
            const response = await fetch('/api/qotd', {});

            if (!response.ok) {
                throw new Error(`Zen Quotes request failed: ${response.status}`);
            }

            const qotd = await response.json();

            renderQuote(qotd);
        } catch (err) {
            console.error('Zen Quotes refresh failed:', err);
        }
    }

    return {
        destroy() {
        }
    };
}