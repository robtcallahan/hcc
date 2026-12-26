export function mount(element, config) {
    element.innerHTML = `
        <div class="calendar-today">
            <div class="calendar-today-header"></div>
            <div class="calendar-today-main"></div>
        </div>
    `;

    const heading = element.querySelector('.calendar-today-header');
    const main = element.querySelector('.calendar-today-main');

    const headerSpan = document.createElement('span');
    heading.appendChild(headerSpan);

    refreshToday();
    const intervalId = setInterval(refreshToday, 5 * 60 * 1000);

    return {
        destroy() {
            clearInterval(intervalId);
        }
    };

    function renderTodaysEvents(calendars, now) {
        const year = now.getFullYear();
        const month = now.getMonth();
        const date = now.getDate();

        main.replaceChildren();

        for (const calendar of calendars) {
            for (const event of calendar.events) {
                const start = new Date(event.start);

                if (start.getFullYear() !== year ||
                    start.getMonth() !== month ||
                    start.getDate() !== date) {
                    continue;
                }

                const startTime = start.toLocaleTimeString("en-GB", { hour: "2-digit", minute: "2-digit" });
                const endTime = new Date(event.end).toLocaleTimeString("en-GB", { hour: "2-digit", minute: "2-digit" });
                const eventFromTo = startTime === endTime ? "📅" : `${startTime}‑${endTime}`;

                const div = document.createElement('div');

                const timeSpan = document.createElement('span');
                timeSpan.classList.add('calendar-today-event-time');
                timeSpan.textContent = eventFromTo;
                timeSpan.style.borderLeft = `3px solid ${calendar.color}`;
                div.appendChild(timeSpan);

                const titleSpan = document.createElement('span');
                titleSpan.classList.add('calendar-today-event');
                titleSpan.textContent = event.title;
                div.appendChild(titleSpan);

                main.appendChild(div);
            }
        }

        if (!main.hasChildNodes()) {
            const div = document.createElement('div');
            div.classList.add('calendar-event');
            div.textContent = "No events!";
            main.appendChild(div);
        }
    }

    async function refreshToday() {
        const now = new Date();
        headerSpan.textContent = `Today ${now.toLocaleDateString()}`;

        try {
            const response = await fetch('/api/calendar');

            if (!response.ok) {
                throw new Error(`Calendar request failed: ${response.status}`);
            }

            const snapshot = await response.json();
            renderTodaysEvents(snapshot.calendars, now);
        } catch (err) {
            console.error('Calendar refresh failed:', err);
        }
    }
}
