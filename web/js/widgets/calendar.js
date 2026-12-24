export function mount(element, config) {
    element.innerHTML = `
        <div class="calendar">
            <div class="calendar-month"></div>
            <div class="calendar-body">
                <div class="calendar-table-wrapper">
                    <table class="calendar-month-view">
                        <thead>
                            <tr>
                                <th scope="col">Sun</th>
                                <th scope="col">Mon</th>
                                <th scope="col">Tue</th>
                                <th scope="col">Wed</th>
                                <th scope="col">Thu</th>
                                <th scope="col">Fri</th>
                                <th scope="col">Sat</th>
                            </tr>
                        </thead>
                        <tbody class="calendar-days"></tbody>
                    </table>
                </div>
                <div class="calendar-events"></div>
            </div>
        </div>
`;

    const now = new Date();
    const year = now.getFullYear();
    const month = now.getMonth();
    const monthLong = now.toLocaleDateString('en-US', {month: 'long'});
    const date = now.getDate();
    const firstDay = new Date(year, month, 1).getDay();
    const daysInMonth = new Date(year, month+1, 0).getDate();

    const calendarMonth = element.querySelector('.calendar-month');
    const calendarDays = element.querySelector('.calendar-days');

    const dayCells = new Map();

    renderMonth();
    refresh();

    return {
        destroy() {
        }
    };

    function renderMonth() {
        calendarMonth.textContent = `${monthLong} ${year}`;
        calendarDays.replaceChildren();
        dayCells.clear();

        const rows = Math.ceil((firstDay + daysInMonth) / 7);

        for (let row = 0; row < rows; row++) {
            const tr = document.createElement('tr');

            for (let col = 0; col < 7; col++) {
                const td = document.createElement('td');
                const dateNum = row * 7 + col - firstDay + 1;

                if (dateNum >= 1 && dateNum <= daysInMonth) {
                    td.textContent = dateNum.toString();
                    dayCells.set(dateNum, td);

                    if (dateNum === date) {
                        td.classList.add('calendar-month-view-today');
                    }
                }

                tr.appendChild(td);
            }

            calendarDays.appendChild(tr);
        }
    }

    async function refresh() {
        try {
            const response = await fetch('/api/calendar');

            if (!response.ok) {
                throw new Error(`Calendar request failed: ${response.status}`);
            }

            const snapshot = await response.json();
            renderEvents(snapshot.calendars);
        } catch (err) {
            console.error('Calendar refresh failed:', err);
        }
    }

    function renderEvents(calendars) {
        element.querySelectorAll('.calendar-event').forEach(el => el.remove());

        for (const calendar of calendars) {
            for (const event of calendar.events) {
                const start = new Date(event.start);

                if (start.getFullYear() !== year || start.getMonth() !== month) {
                    continue;
                }

                const cell = dayCells.get(start.getDate());

                if (!cell) {
                    continue;
                }

                const eventEl = document.createElement('div');
                eventEl.classList.add('calendar-event');
                eventEl.textContent = event.title;
                eventEl.style.borderLeft = `3px solid ${calendar.color}`;

                cell.appendChild(eventEl);
            }
        }
    }
}