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

    const calendarMonth = document.querySelector('.calendar-month');
    const calendarDays = document.querySelector('.calendar-days');

    renderMonth();

    function renderMonth() {
        calendarMonth.textContent = `${monthLong} ${year}`;

        const rows = daysInMonth / 7 > 4 ? 5 : 4;
        let dateNum = 1;
        let start = false;
        for (let row = 1; row <= rows; row++) {
            const tr = document.createElement('tr');

            for (let col = 0; col <= 6; col++) {
                const td = document.createElement('td');

                if (dateNum === date) {
                    td.classList.add("calendar-month-view-today");
                }

                if (start && dateNum <= daysInMonth) {
                    td.textContent = dateNum.toString();
                    dateNum++;
                }
                if (!start && col === firstDay) {
                    td.textContent = dateNum.toString();
                    dateNum++;
                    start = true;
                }

                tr.appendChild(td);
            }
            calendarDays.appendChild(tr);
        }
        const td = document.createElement('td');

    }

    return {
        destroy() {
        }
    };
}