export function mount(element, config) {
    const display = document.createElement("div");

    display.className = "clock-display";

    element.replaceChildren(display);

    function update() {
        display.textContent = new Date().toLocaleTimeString();
    }

    update();

    const timerId = setInterval(update, 1000);

    return {
        destroy() {
            clearInterval(timerId);
        }
    };
}