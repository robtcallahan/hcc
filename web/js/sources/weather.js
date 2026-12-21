    import { publish } from "../core/pubsub.js";

    export function createWeatherSource(config) {
        const base = "/api/weather";
        let timerId = null;

        async function refresh() {
            // Build URL.
            const weatherURL = `${base}?lat=${config.latitude}&lon=${config.longitude}`;

            // Fetch forecast.
            const response = await fetch(weatherURL);

            // Check response status.
            if (!response.ok) {
                throw new Error(`Weather request failed: ${response.status} ${response.statusText}`);
            }

            // Parse JSON.
            const forecast = await response.json();

            // Publish forecast.
            publish("weather", forecast);
        }

        function start() {
            if (timerId !== null) {
                return;
            }

            const poll = () => {
                refresh().catch(error => console.error(error));
            };

            poll()

            timerId = setInterval(poll, config.refreshInterval);
        }

        function stop() {
            clearInterval(timerId);
            timerId = null;
        }

        return {
            start,
            stop,
            refresh,
        };
    }
