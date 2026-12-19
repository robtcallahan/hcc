import {mountWidget} from "./registry.js";

const instances = new Map();

export async function mount(element, config) {
    if (instances.has(config.id)) {
        throw new Error(`Widget already mounted: ${config.id}`);
    }

    const instance = await mountWidget(element, config);

    if (instance !== null) {
        instances.set(config.id, instance);
    }
}

export function destroy(id) {
    if (!instances.has(id)) {
        throw new Error(`Widget already destroyed or does not exist: ${id}`);
    }

    const instance = instances.get(id);
    instance.destroy();
    instances.delete(id);
}

export function destroyAll() {
    for (const id of instances.keys()) {
        destroy(id);
    }
}