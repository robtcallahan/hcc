import { subscribe } from "../core/pubsub.js";

export function mount(element, config) {

    element.innerHTML = `
    <div class="weather-daily">
        <h3>Seven-day forecast</h3>

        <svg viewBox="0 0 600 140">
            <polyline class="temperature-high"
                      fill="none"
                      stroke="#fbbf24"
                      stroke-width="2" />

            <polyline class="temperature-low"
                      fill="none"
                      stroke="#60a5fa"
                      stroke-width="2" />
        </svg>
    </div>
`;
    const highLine = element.querySelector(".temperature-high");
    const lowLine = element.querySelector(".temperature-low");

    function render(forecast) {
        const daily = forecast.daily;

        const highTemps = daily.map(day => day.high_temperature);
        const lowTemps = daily.map(day => day.low_temperature);

        const top = 10;
        const bottom = 110;
        const left = 40;
        const right = 560;

        const plotWidth = right - left;
        const plotHeight = 100;

        highLine.setAtrribute("points", highTemps
            .map((temp, index) => `${toX(index)},${toY(temp)}`)
            .join(" "));

        lowLine.setAttribute("points", lowTemps
            .map((temp, index) => `${toX(index)},${toY(temp)}`)
            .join(" "));

        function toY(temp) {
            return bottom - temp;
        }

        function toX(index) {
            return left + index * (plotWidth / (daily.length - 1));
        }    }


    const unsubscribe = subscribe("weather", render);

    return {
        destroy() {
            unsubscribe();
        }
    };
}