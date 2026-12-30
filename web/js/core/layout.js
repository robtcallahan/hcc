export function renderLayout(container, config) {
    const { layout, widgets } = config;

    container.style.gridTemplateColumns =
        `repeat(${layout.columns}, minmax(0, 1fr))`;

    container.style.gridTemplateRows =
        `repeat(${layout.rows}, minmax(0, 1fr))`;

    container.style.gap = `${layout.gap}px`;

    container.replaceChildren();

    for (const widget of widgets) {
        if (!widget.enabled) {
            continue;
        }

        const element = createWidget(widget);
        container.appendChild(element);
    }
}

function createWidget(widget) {
    const element = document.createElement("section");

    element.id = widget.id;
    element.className = "widget";
    element.dataset.type = widget.type;

    element.style.gridColumn =
        `${widget.column} / span ${widget.width}`;

    element.style.gridRow =
        `${widget.row} / span ${widget.height}`;

    element.textContent = widget.title;
    element.style.color = "var(--color-accent)";


    return element;
}