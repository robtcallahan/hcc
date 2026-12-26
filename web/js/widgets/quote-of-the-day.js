export function mount(element, config) {
    element.innerHTML = `
        <div class="qotd">
            <div class="qotd-header">Quote of the Day</div>
            <div class="qotd-main">
                <div class="qotd-quote"></div>
                <div class="qotd-author">
            </div>
        </div>
`;

    const title = element.querySelector(".todo-title");
    const stale = element.querySelector(".todo-stale");
    const qotd = element.querySelector('.qotd');
    const quote = element.querySelector('.qotd-quote');
    const author = element.querySelector('.qotd-author');

    // getQuoteOfTheDay();
    renderQuote("blah");

    function renderQuote(q) {
        // quote.textContent = q.q;
        // author.textContent = q.a;
        quote.textContent = "Change is hardest at the beginning, messiest in the middle and best at the end.";
        author.textContent = "— Robin Sharma";
    }

    async function getQuoteOfTheDay() {
        try {
            const response = await fetch('https://zenquotes.io/api/today');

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