import { subscribe } from "../core/pubsub.js";
import { weatherIcon } from "../utils/weather-icons.js";

export function mount(element, config) {
    const vbHeight = 140;
    const vbWidth = 600;
    const highsColor = "#fbbf24";
    const lowsColor = "#60a5fa";

    element.innerHTML = `
        <div class="weather-daily">
            <div class="weather-header">
                <span class="weather-location"></span>
                <span class="weather-stale" hidden>Stale data</span>
            </div>
    
            <div class="weather-main">
                <svg viewBox="0 0 ${vbWidth} ${vbHeight}" preserveAspectRatio="none">
<!--                <svg viewBox="0 0 ${vbWidth} ${vbHeight}">-->
                    <g class="chart-grid"></g>
                    <g class="chart-x-labels"></g>
                    <g class="chart-y-labels"></g>
                    <g class="chart-data-points"></g>
                    <g class="chart-data-values"></g>
                    <g class="chart-precipitation-values"></g>
                    <polyline class="temperature-high"
                              fill="none"
                              stroke="${highsColor}"
                              stroke-width="2" />
        
                    <polyline class="temperature-low"
                              fill="none"
                              stroke="${lowsColor}"
                              stroke-width="2" />
                </svg>
            </div>
  
            <div class="weather-updated"></div>
      </div>
`;
    const location = element.querySelector(".weather-location");
    const updated = element.querySelector(".weather-updated");
    const stale = element.querySelector(".weather-stale");

    location.textContent = `${config.locationName}:  ${config.title}`;

    const grid = element.querySelector(".chart-grid");
    const xLabels = element.querySelector(".chart-x-labels");
    const yLabels = element.querySelector(".chart-y-labels");
    const dataPoints = element.querySelector(".chart-data-points");
    const dataValues = element.querySelector(".chart-data-values");
    const precipitationValues = element.querySelector(".chart-precipitation-values");

    const highLine = element.querySelector(".temperature-high");
    const lowLine = element.querySelector(".temperature-low");

    const svgNS = "http://www.w3.org/2000/svg";

    const top = 10;
    const bottom = 110;
    const left = 40;
    const right = 560;

    const plotWidth = right - left;
    const plotHeight = bottom - top;

    drawGridLines(0, 100, 25);
    drawYLabels(0, 100, 25);

    function render(forecast) {
        const daily = forecast.daily;

        const highTemps = daily.map(day => day.high_temperature);
        const lowTemps = daily.map(day => day.low_temperature);

        highLine.setAttribute("points", highTemps
            .map((temp, index) => `${toX(index, daily.length)},${toY(temp)}`)
            .join(" "));

        lowLine.setAttribute("points", lowTemps
            .map((temp, index) => `${toX(index, daily.length)},${toY(temp)}`)
            .join(" "));

        drawXLabels(forecast.timezone, daily);

        dataPoints.replaceChildren();
        drawDataPoints(highTemps, highsColor);
        drawDataPoints(lowTemps, lowsColor);

        dataValues.replaceChildren();
        drawValues(highTemps, -10);
        drawValues(lowTemps, 12);

        precipitationValues.replaceChildren();
        drawPrecipitation(daily);

        stale.hidden = !forecast.stale;

        updated.textContent = "Last updated " +
            new Date(forecast.fetched_at).toLocaleTimeString([], {
                hour: "numeric",
                minute: "2-digit",
                timeZone: forecast.timezone
            });
    }

    function drawPrecipitation(daily) {
        daily.forEach((day, index) => {
            const text = document.createElementNS(svgNS, "text");
            text.setAttribute("x", toX(index, daily.length));
            text.setAttribute("y", (bottom + 27).toString());
            text.setAttribute("fill", "var(--color-text-muted)");
            text.setAttribute("font-size", "11");
            text.setAttribute("text-anchor", "middle");
            text.setAttribute("dominant-baseline", "middle");
            text.textContent = `${day.precipitation_accumulation.toFixed(1)}"`;

            precipitationValues.appendChild(text);
        });
    }

    function drawValues(temps, offset) {
        temps.forEach((temp, index) => {
            const text = document.createElementNS(svgNS, "text");
            text.setAttribute("x", toX(index, temps.length));
            text.setAttribute("y", toY(temp) + offset);
            text.setAttribute("fill", "var(--color-text-muted)");
            text.setAttribute("font-size", "11");
            text.setAttribute("text-anchor", "middle");
            text.setAttribute("dominant-baseline", "middle");
            text.textContent = `${temp.toFixed(0)}°F`;

            dataValues.appendChild(text);
        });
    }

    function drawDataPoints(temps, color) {
        temps.forEach((temp, index) => {
            const circle = document.createElementNS(svgNS, "circle");
            circle.setAttribute("cx", toX(index, temps.length));
            circle.setAttribute("cy", toY(temp));
            circle.setAttribute("r", "2.5");
            circle.setAttribute("fill", color);

            dataPoints.appendChild(circle);
        });
    }

    function drawXLabels(timezone, daily) {
        xLabels.replaceChildren();

        daily.forEach((day, index) => {
            const text = document.createElementNS(svgNS, "text");

            const dayName = new Date(day.date).toLocaleDateString("en-US", {
                weekday: "short",
                timeZone: timezone
            });

            text.setAttribute("x", toX(index, daily.length));
            text.setAttribute("y", (bottom + 15).toString());
            text.setAttribute("fill", "var(--color-text-muted)");
            text.setAttribute("font-size", "11");
            text.setAttribute("text-anchor", "middle");
            text.setAttribute("dominant-baseline", "middle");

            text.textContent = dayName;

            const icon = document.createElementNS(svgNS, "tspan");
            icon.setAttribute("dx", "4");
            icon.setAttribute("font-size", "14");
            icon.textContent = weatherIcon(day.weather_condition);

            text.appendChild(icon);
            xLabels.appendChild(text);
        });
    }

    function drawYLabels(from, to, increment) {
        for (let y = from; y <= to; y += increment) {
            const text = document.createElementNS(svgNS, "text");
            text.setAttribute("x", "28");
            text.setAttribute("y", toY(y));
            text.setAttribute("fill", "var(--color-text-muted)");
            text.setAttribute("font-size", "11");
            text.setAttribute("text-anchor", "end");
            text.setAttribute("dominant-baseline", "middle");
            text.textContent = y.toString() + "°F";

            yLabels.appendChild(text);
        }
    }

    function drawGridLines(from, to, increment) {
        for (let y = from; y <= to; y += increment) {
            const line = document.createElementNS(svgNS, "line");

            line.setAttribute("x1", left.toString());
            line.setAttribute("x2", right.toString());
            line.setAttribute("y1", toY(y));
            line.setAttribute("y2", toY(y));
            line.setAttribute("stroke", "var(--color-border)");

            grid.appendChild(line);
        }
    }

    function toY(temp) {
        return bottom - temp;
    }

    function toX(index, count) {
        return left + index * (plotWidth / (count - 1));
    }

    const unsubscribe = subscribe("weather", render);

    return {
        destroy() {
            unsubscribe();
        }
    };
}