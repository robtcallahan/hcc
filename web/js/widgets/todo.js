export function mount(element, config) {
    element.innerHTML = `
        <div class="todo">
            <div class="todo-header">
                <span class="todo-title"></span>
                <span class="todo-stale" hidden>Stale data</span>
            </div>
            <div class="todo-projects"></div>
            <div class="todo-status" role="status"></div>
        </div>
    `;

    const title = element.querySelector(".todo-title");
    const projectsEl = element.querySelector(".todo-projects");
    const stale = element.querySelector(".todo-stale");
    const status = element.querySelector(".todo-status");

    title.textContent = config.title ?? "Things To Do";
    status.textContent = "Loading tasks…";

    const refreshInterval = 60_000;
    let timer;
    let controller;
    let destroyed = false;
    let hasData = false;

    function render(snapshot) {
        projectsEl.replaceChildren();

        snapshot.projects.sort((a, b) => b.name.localeCompare(a.name));
        for (const project of snapshot.projects) {
            const section = document.createElement("section");
            section.className = "todo-project";

            const heading = document.createElement("h3");
            heading.className = "todo-project-title";
            heading.textContent = `${project.name} (${project.tasks.length})`;
            section.appendChild(heading);

            const list = document.createElement("ul");
            list.className = "todo-list";

            for (const task of project.tasks) {
                const row = document.createElement("li");
                row.className = "todo-task";

                const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
                svg.setAttribute("viewBox", "0 0 16 16");
                svg.setAttribute("aria-hidden", "true");
                svg.classList.add("todo-checkbox");
                const rect = document.createElementNS("http://www.w3.org/2000/svg", "rect");
                rect.setAttribute("x", "1.5");
                rect.setAttribute("y", "1.5");
                rect.setAttribute("width", "13");
                rect.setAttribute("height", "13");
                rect.setAttribute("rx", "3");
                svg.appendChild(rect);

                const label = document.createElement("span");
                label.textContent = task.title.trim();
                label.className = "todo-task-title";

                row.append(svg, label);
                list.appendChild(row);
            }

            section.appendChild(list);
            projectsEl.appendChild(section);
        }

        if (!projectsEl.hasChildNodes()) {
            const message = document.createElement("div");
            message.className = "todo-empty";
            message.textContent = "All caught up!";
            projectsEl.appendChild(message);
        }

        stale.hidden = !snapshot.stale;
        status.textContent = "Last updated " + new Date(snapshot.fetchedAt).toLocaleTimeString([], {
            hour: "numeric",
            minute: "2-digit"
        });
        hasData = true;
    }

    async function refresh() {
        controller = new AbortController();
        try {
            const response = await fetch("/api/todos", { signal: controller.signal, cache: "no-store" });
            if (!response.ok) {
                throw new Error(`Tasks request failed: ${response.status}`);
            }

            const snapshot = await response.json();
            if (!destroyed) {
                render(snapshot);
            }
        } catch (error) {
            if (!destroyed) {
                console.error("Todo refresh failed:", error);
                stale.hidden = !hasData;
                if (!hasData) {
                    status.textContent = "Tasks temporarily unavailable";
                }
            }
        } finally {
            if (!destroyed) {
                timer = setTimeout(refresh, refreshInterval);
            }
        }
    }

    void refresh();

    return {
        destroy() {
            destroyed = true;
            clearTimeout(timer);
            controller?.abort();
        }
    };
}
