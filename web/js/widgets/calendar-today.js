export function mount(element, config) {
    element.innerHTML = `
        <div class="calendar-today">
            <div class="calendar-today-header"></div>
            <div class="calendar-today-main"></div>
        </div>
    `;

    const heading = element.querySelector('.calendar-today-header');
    const main = element.querySelector('.calendar-today-main');

    const now = new Date();
    const year = now.getFullYear();
    const month = now.getMonth();
    const date = now.getDate();

    const headDiv = document.createElement('div');
    headDiv.classList.add('calendar-today-head');
    headDiv.textContent = "Today";
    heading.appendChild(headDiv);

    refreshToday();

    return {
        destroy() {
        }
    };

    function renderTodaysEvents(calendars) {
        main.replaceChildren();

        for (const calendar of calendars) {
            for (const event of calendar.events) {
                const start = new Date(event.start);
                const end = new Date(event.end);

                if (start.getFullYear() !== year ||
                    start.getMonth() !== month ||
                    start.getDate() !== date) {
                    continue;
                }
                const startTime = new Date(event.start).toLocaleTimeString("en-GB", { hour: "2-digit", minute: "2-digit" });
                const endTime = new Date(event.end).toLocaleTimeString("en-GB", { hour: "2-digit", minute: "2-digit" });

                const div = document.createElement('div');

                let span = document.createElement('span');
                span.classList.add('calendar-today-event-time');
                span.textContent = `${startTime} - ${endTime}`;
                span.style.borderLeft = `3px solid ${calendar.color}`;
                div.appendChild(span);

                span = document.createElement('span');
                span.classList.add('calendar-today-event');
                span.textContent = event.title;

                div.appendChild(span);
                main.appendChild(div);
            }
        }

        if (!main.hasChildNodes()) {
            const div = document.createElement('div');
            div.classList.add('calendar-event');
            div.textContent = "No events!";
            // div.style.borderLeft = `3px solid ${calendar.color}`;

            main.appendChild(div);
        }
    }

    async function refreshToday() {
        try {
            const response = await fetch('/api/calendar');

            if (!response.ok) {
                throw new Error(`Calendar request failed: ${response.status}`);
            }

            const snapshot = await response.json();
            renderTodaysEvents(snapshot.calendars);
        } catch (err) {
            console.error('Calendar refresh failed:', err);
        }
    }

}