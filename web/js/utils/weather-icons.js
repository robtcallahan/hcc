export function weatherIcon(condition, timeOfDay = "Day") {
    const night = timeOfDay === "Night";

    if (!condition) return "🌡️";
    if (condition.includes("thunderstorm")) return "⛈️";
    if (condition.includes("snow")) return "🌨️";
    if (condition.includes("freezing")) return "🌨️";
    if (condition.includes("rain")) return "🌧️";
    if (condition.includes("drizzle")) return "🌦️";
    if (condition.includes("fog")) return "🌫️";
    if (condition === "overcast") return "☁️";
    if (condition === "partly_cloudy") return night ? "☁️" : "⛅";
    if (condition === "mainly_clear") return night ? "🌙" : "🌤️";
    if (condition === "clear_sky") return night ? "🌙" : "☀️";

    return "🌡️";
}