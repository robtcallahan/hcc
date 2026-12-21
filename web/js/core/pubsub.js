const topics = new Map();

export function subscribe(topic, callback) {
    if (!topics.has(topic)) {
        topics.set(topic, new Set());
    }

    const subscribers = topics.get(topic);
    subscribers.add(callback);

    return () => {
        subscribers.delete(callback);

        if (subscribers.size === 0) {
            topics.delete(topic);
        }
    }
}

export function publish(topic, data) {
    if (!topics.has(topic)) {
        return;
    }

    const subscribers = topics.get(topic);
    for (const callback of subscribers) {
        callback(data);
    }
}