import { subscribe } from "../core/pubsub.js";

export function mount(element, config) {
    element.innerHTML = `
        <div class="weather-display">
            <div class="weather-header">
                <span class="weather-location"></span>
                <span class="weather-stale" hidden>Stale data</span>
            </div>
            <div class="weather-main">
                <div>
                    <div class="weather-temperature">--</div>
                    <div class="weather-condition">Loading...</div>
                </div>
            
                <div class="weather-high-low">
                    <div class="weather-high">
                        <span class="weather-arrow">↑</span>
                        <span>58°</span>
                    </div>
                    <div class="weather-low">
                        <span class="weather-arrow">↓</span>
                        <span>35°</span>
                    </div>
                </div>
            
                <div class="weather-icon"></div>
            </div>
            <div class="weather-details">
                <div>
                    <div class="weather-label">Humidity</div>
                    <div class="weather-humidity">--</div>
                </div>
                <div>
                    <div class="weather-label">Wind</div>
                    <div class="weather-wind">--</div>
                </div>
                <div>
                    <div class="weather-label">Sunrise</div>
                    <div class="weather-sunrise">--</div>
                </div>
                <div>
                    <div class="weather-label">Sunset</div>
                    <div class="weather-sunset">--</div>
                </div>
            </div>

            <div class="weather-updated"></div>
        </div>
    `;

    const location = element.querySelector(".weather-location");
    const temperature = element.querySelector(".weather-temperature");
    const condition = element.querySelector(".weather-condition");
    const icon = element.querySelector(".weather-icon");
    const humidity = element.querySelector(".weather-humidity");
    const wind = element.querySelector(".weather-wind");
    const sunrise = element.querySelector(".weather-sunrise");
    const sunset = element.querySelector(".weather-sunset");
    const updated = element.querySelector(".weather-updated");
    const stale = element.querySelector(".weather-stale");

    location.textContent = `${config.locationName}:  ${config.title}`;

    function render(forecast) {
        const current = forecast.current;
        const today = forecast.daily[0];

        temperature.textContent = current.temperature == null
            ? "--"
            : `${current.temperature.toFixed(1)}°F`;

        condition.textContent = current.weather_condition
            ?.replaceAll("_", " ") ?? "Unknown";

        humidity.textContent = current.relative_humidity == null
            ? "--"
            : `${current.relative_humidity}%`;

        wind.textContent = current.wind_speed == null
            ? "--"
            : `${current.wind_speed} mph`;

        sunrise.textContent = today.sunrise == null
            ? "--"
            : `${new Date(today.sunrise).toLocaleTimeString([], {
                hour: "numeric",
                minute: "2-digit",
                timeZone: forecast.timezone
            })}`;

        sunset.textContent = today.sunset == null
            ? "--"
            : `${new Date(today.sunset).toLocaleTimeString([], {
                hour: "numeric",
                minute: "2-digit",
                timeZone: forecast.timezone
            })}`;

        icon.textContent = weatherIcon(
            current.weather_condition,
            current.time_of_day
        );

        stale.hidden = !forecast.stale;

        updated.textContent = "Last updated " +
            new Date(forecast.fetched_at).toLocaleTimeString([], {
                hour: "numeric",
                minute: "2-digit",
                timeZone: forecast.timezone
            });
    }

    const unsubscribe = subscribe("weather", render);

    return {
        destroy() {
            unsubscribe();
        }
    };
}

function weatherIcon(condition, timeOfDay) {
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