export function mount(element, config) {
    element.innerHTML = `
        <div class="news">
        </div>
    `;

    const {
        refreshInterval = 300000,
        rotationInterval = 30000,
        numCategoriesToDisplay = 4,
        lookbackHours = 12,
        maxItems = 20,
        includeCategories = [],
        excludeCategories = [],
        categoryGroups = {}
    } = config;

    const news = element.querySelector('.news');
    const parser = new DOMParser();

    const displayedIDs = new Set();

    let articles = [];
    let groupedArticles = new Map();
    let visibleStories = [];

    refresh();
    const intervalId = setInterval(refresh, refreshInterval);
    const rotationId = setInterval(rotateNews, rotationInterval);

    // rotateNews() — advance stories and replace exhausted categories.
    function rotateNews() {
        // set a flag so that we know when it's time to reset the rotation
        let rotated = false

        // Iterate over visibleStories.
        for (const story of visibleStories) {
            // Retrieve the articles belonging to each story's category.
            const articles = groupedArticles.get(story.groupName);

            // Find the first article whose ID is not in displayedIDs.
            const nextArticle = articles.find(article => !displayedIDs.has(article.id));

            if (nextArticle) {
                // Replace story.article with that article.
                // Add its ID to displayedIDs.
                story.article = nextArticle;
                displayedIDs.add(nextArticle.id);
                rotated = true;
            } else {
                // Current category is exhausted; look for a replacement category.
                // Determine which categories are currently visible.
                const visibleCategories = new Set(visibleStories.map(story => story.groupName));

                // Find a non-visible category containing at least one undisplayed article.
                const nextCategory = [...groupedArticles.keys()].find(category => !visibleCategories.has(category)
                    && groupedArticles.get(category).some(article => !displayedIDs.has(article.id)));
                if (nextCategory) {
                    // Find an undisplayed article in that category.
                    const replacementArticle = groupedArticles.get(nextCategory).find(article => !displayedIDs.has(article.id));

                    if (replacementArticle) {
                        // Replace both story.groupName and story.article.
                        // Add the new article's ID to displayedIDs.
                        story.groupName = nextCategory;
                        story.article = replacementArticle;
                        displayedIDs.add(replacementArticle.id);
                        rotated = true;
                    }
                }
            }
        }
        if (!rotated) {
            selectStories()
        }
        renderNews();
    }

    // renderNews() — display the currently selected stories.
    function renderNews() {
        news.replaceChildren();

        for (const { groupName, article } of visibleStories) {
            // Create the category column
            const catColumn = document.createElement("div");
            catColumn.classList.add("news-column");

            // Create the category header
            const catHeader = document.createElement("div");
            catHeader.classList.add("news-category");
            catHeader.textContent = groupName;
            catColumn.append(catHeader);

            // Create the article headline
            const headline = document.createElement("div");
            headline.classList.add("news-headline");
            headline.textContent = article.title;
            catColumn.append(headline);

            // Create the article description
            const description = document.createElement("div");
            description.classList.add("news-description");
            const doc = parser.parseFromString(article.description, "text/html");
            description.textContent = doc.querySelector("p")?.textContent ?? doc.body.textContent;
            catColumn.append(description);

            // Append the column to news
            news.append(catColumn);
        }
    }

    function selectStories() {
        visibleStories = [];
        displayedIDs.clear();

        outer:
        for (const [groupName, articles] of groupedArticles.entries()) {
            for (const article of articles) {
                if (visibleStories.length === numCategoriesToDisplay) {
                    break outer;
                }
                if (!displayedIDs.has(article.id)) {
                    displayedIDs.add(article.id);
                    visibleStories.push({ groupName, article });
                    continue outer;
                }
            }
        }
    }

    // groupArticles(articles) — organize articles according to categoryGroups.
    function groupArticles(articles) {
        const grouped = new Map();

        for (const article of articles) {
            for (const groupName of Object.keys(categoryGroups)) {
                const cats = categoryGroups[groupName].map(g => g.toLowerCase());
                const articleCats = article.categories ?? [];

                if (articleCats.some(cat => cats.includes(cat.toLowerCase()))) {
                    if (!grouped.has(groupName)) {
                        const g = [article];
                        grouped.set(groupName, g);
                    } else {
                        const g = grouped.get(groupName);
                        g.push(article);
                    }
                }
            }
        }
        return grouped;
    }

    // filterArticles(articles) — apply the time window and inclusion/exclusion rules.
    function filterArticles(articles) {
        const filtered = [];

        const cutoff = Date.now() - lookbackHours * 60 * 60 * 1000;
        const includeCats = includeCategories.map(cat => cat.toLowerCase());
        const excludeCats = excludeCategories.map(cat => cat.toLowerCase());

        for (const article of articles) {
            // check if inside lookback window
            if (new Date(article.publishedAt).getTime() < cutoff) {
                continue;
            }

            // check if article is in config include array
            if (includeCategories.length > 0 &&
                !article.categories.some(cat => includeCats.includes(cat.toLowerCase()))) {
                continue;
            }

            // check if article category is excluded
            if (article.categories.some(cat => excludeCats.includes(cat.toLowerCase()))) {
                continue;
            }

            filtered.push(article);
        }
        filtered.sort((a, b) => new Date(b.publishedAt).getTime() - new Date(a.publishedAt).getTime());
        return filtered.slice(0, maxItems);
    }

    async function refresh() {
        try {
            const response = await fetch('/api/news');

            if (!response.ok) {
                throw new Error(`News request failed: ${response.status}`);
            }

            articles = await response.json();
            groupedArticles = groupArticles(filterArticles(articles));
            selectStories();
            renderNews();
        } catch (err) {
            console.error('News refresh failed:', err);
        }
    }

    return {
        destroy() {
            clearInterval(intervalId);
            clearInterval(rotationId);
        }
    }
}
