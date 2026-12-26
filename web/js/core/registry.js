const registry = new Map([
    ["clock", () => import("../widgets/clock.js")],
    ["clock-analog", () => import("../widgets/clock-analog.js")],
    ["weather", () => import("../widgets/weather.js")],
    ["weather-daily", () => import("../widgets/weather-daily.js")],
    ["calendar", () => import("../widgets/calendar.js")],
    ["calendar-today", () => import("../widgets/calendar-today.js?v=2")],
    ["todo", () => import("../widgets/todo.js")],
    ["qotd", () => import("../widgets/quote-of-the-day.js")]
]);

export async function mountWidget(element, config) {
    const loader = registry.get(config.type);

    if (!loader) {
        return null;
    }

    const module = await loader();

    return module.mount(element, config);
}
