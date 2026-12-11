type Listener = (message: string) => void;

let listener: Listener | null = null;

export function toast(message: string) {
    listener?.(message);
}

export function onToast(next: Listener) {
    listener = next;

    return () => {
        listener = null;
    };
}
