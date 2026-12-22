export function mount(element, config) {
    const vbHeight = 240;
    const vbWidth = 240;
    const centerX = 120;
    const centerY = 120;
    const outerRadius = 108;

    element.innerHTML = `
        <div class="clock-analog">
            <svg viewBox="0 0 ${vbWidth} ${vbHeight}">
              <circle 
                cx="${centerX}" 
                cy="${centerY}" 
                r="${outerRadius}" 
                fill="none"
                stroke="var(--color-clock-ticks)"
                stroke-width="2"/>
                <g class="clock-ticks"></g>
                <g class="clock-numbers"></g>
                <g class="clock-hour-hand"></g>
                <g class="clock-minute-hand"></g>
                <g class="clock-second-hand"></g>
            </svg>
        </div>
        <div class="clock-analog-date"></div>
`;

    const svgNS = "http://www.w3.org/2000/svg";

    const clockDate = element.querySelector(".clock-analog-date");
    const hourHand = element.querySelector(".clock-hour-hand");
    const minuteHand = element.querySelector(".clock-minute-hand");
    const secondHand = element.querySelector(".clock-second-hand");
    const ticks = element.querySelector(".clock-ticks");
    const numbers = element.querySelector(".clock-numbers");

    const hourLine = document.createElementNS(svgNS, "line");
    const minuteLine = document.createElementNS(svgNS, "line");
    const secondLine = document.createElementNS(svgNS, "line");

    const tickLength = 8;
    const tickWidth = 1;
    const tickColor = "var(--color-clock-ticks)";

    const tickLengthAccent = 16;
    const tickWidthAccent = 3;
    const tickColorAccent = "var(--color-clock-ticks-accent)";

    const secondHandLength = 65;
    const secondHandWidth = 2;
    const minuteHandLength = 65;
    const minuteHandWidth = 4;
    const hourHandLength = 45;
    const hourHandWidth = 4;

    const gap = 5;
    const innerRadius = outerRadius - gap - tickLength;
    const innerRadiusAccent = outerRadius - gap - tickLengthAccent;

    let addDegrees = 6;

    drawTickMarks();
    drawNumbers();

    function update() {
        updateDate();
        updateHourHand();
        updateMinuteHand();
        updateSecondHand();
    }
    update();
    const timerId = setInterval(update, 1000);

    function updateDate() {
        const date = new Date();
        const formatted = date.toLocaleDateString('en-US', {
            weekday: 'long',
            month: 'long',
            day: 'numeric',
            year: 'numeric'
        });
        clockDate.textContent = formatted;
    }

    function updateHourHand() {
        let hours = new Date().getHours();
        hours = hours % 12 || 12;
        const minutes = new Date().getMinutes();

        const degrees = hours * 30 + (minutes % 5);
        const radians = degrees * Math.PI / 180;
        let x2 = centerX + (hourHandLength * Math.sin(radians));
        let y2 = centerY - (hourHandLength * Math.cos(radians));

        hourLine.setAttribute("x1", centerX.toString());
        hourLine.setAttribute("y1", centerY.toString());
        hourLine.setAttribute("x2", x2.toString());
        hourLine.setAttribute("y2", y2.toString());

        if (hourHand.firstElementChild === null) {
            hourLine.setAttribute("stroke-width", `${hourHandWidth}`);
            hourLine.setAttribute("stroke", tickColorAccent);
            hourHand.appendChild(hourLine);
        }
    }

    function updateMinuteHand() {
        const minutes = new Date().getMinutes();
        const radians = minutes * 6 * Math.PI / 180;
        const x2 = centerX + (minuteHandLength * Math.sin(radians));
        const y2 = centerY - (minuteHandLength * Math.cos(radians));

        minuteLine.setAttribute("x1", centerX.toString());
        minuteLine.setAttribute("y1", centerY.toString());
        minuteLine.setAttribute("x2", x2.toString());
        minuteLine.setAttribute("y2", y2.toString());

        if (minuteHand.firstElementChild === null) {
            minuteLine.setAttribute("stroke-width", `${minuteHandWidth}px`);
            minuteLine.setAttribute("stroke", tickColorAccent);
            minuteHand.appendChild(minuteLine);
        }
    }

    function updateSecondHand() {
        const seconds = new Date().getSeconds();
        const degrees = seconds * 6;
        let radians = degrees * Math.PI / 180;
        let x2 = centerX + (secondHandLength * Math.sin(radians));
        let y2 = centerY - (secondHandLength * Math.cos(radians));

        secondLine.setAttribute("x1", centerX.toString());
        secondLine.setAttribute("y1", centerY.toString());
        secondLine.setAttribute("x2", x2.toString());
        secondLine.setAttribute("y2", y2.toString());

        if (secondHand.firstElementChild === null) {
            secondLine.setAttribute("stroke-width", `${secondHandWidth}`);
            secondLine.setAttribute("stroke", "var(--color-clock-second-hand)");
            secondHand.appendChild(secondLine);
        }
    }

    function drawNumbers() {
        for (let number = 1; number <= 12; number++) {
            const text = document.createElementNS(svgNS, "text");

            let degrees = addDegrees * 5 * number;
            const radians = degrees * Math.PI / 180;
            const radius = innerRadiusAccent - 15;
            const x = centerX + (radius * Math.sin(radians));
            const y = centerY - (radius * Math.cos(radians));

            text.setAttribute("x", x.toString());
            text.setAttribute("y", y.toString());
            text.setAttribute("fill", "var(--color-clock-numbers)");
            text.setAttribute("font-size", "16");
            text.setAttribute("text-anchor", "middle");
            text.setAttribute("dominant-baseline", "central");
            text.textContent = number.toString();

            numbers.appendChild(text);
        }
    }

    function drawTickMarks() {
        let radius, width = 0;
        let color = "";

        for (let i = 0; i < 60; i++) {
            const line = document.createElementNS(svgNS, "line");

            const radians = addDegrees * i * Math.PI / 180;

            const x1 = centerX + ((outerRadius - gap) * Math.sin(radians));
            const y1 = centerY - ((outerRadius - gap) * Math.cos(radians));

            if (i % 5 === 0) {
                radius = innerRadiusAccent;
                width = tickWidthAccent;
                color = tickColorAccent;
            } else {
                radius = innerRadius;
                width = tickWidth;
                color = tickColor;
            }

            const x2 = centerX + (radius * Math.sin(radians));
            const y2 = centerY - (radius * Math.cos(radians));

            line.setAttribute("x1", x1.toString());
            line.setAttribute("y1", y1.toString());
            line.setAttribute("x2", x2.toString());
            line.setAttribute("y2", y2.toString());
            line.setAttribute("stroke-width", `${width}`);
            line.setAttribute("stroke", color);

            ticks.appendChild(line);
        }
    }

    return {
        destroy() {
            clearInterval(timerId);
        }
    };
}