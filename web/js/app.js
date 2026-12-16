import { renderLayout } from "./core/layout.js";
import { mountWidget } from "./core/registry.js";

async function init() {
    const container = document.getElementById("dashboard");

    try {
        const response = await fetch("/api/dashboard");

        if (!response.ok) {
            throw new Error(`HTTP error: ${response.status}`);
        }

        const config = await response.json();

        renderLayout(container, config);

        for (const widget of config.widgets) {
            if (!widget.enabled) {
                continue;
            }

            const element = document.getElementById(widget.id);

            await mountWidget(element, widget);
        }
    } catch (error) {
        console.error("Dashboard initialization failed:", error);
        container.textContent = "Unable to initialize dashboard.";
    }
}

await init();