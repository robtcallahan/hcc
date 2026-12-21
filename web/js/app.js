import { renderLayout } from "./core/layout.js";
import { mount } from "./core/manager.js";
import { createWeatherSource } from "./sources/weather.js";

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

            await mount(element, widget);
        }

        if (config.sources?.weather) {
            const weatherSource = createWeatherSource(config.sources.weather);
            weatherSource.start();
        }
    } catch (error) {
        console.error("Dashboard initialization failed:", error);
        container.textContent = "Unable to initialize dashboard.";
    }
}

await init();