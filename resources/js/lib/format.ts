export function formatDuration(ms: number | null): string {
    if (ms === null) {
        return '';
    }

    const total = Math.round(ms / 1000);
    const hours = Math.floor(total / 3600);
    const minutes = Math.floor((total % 3600) / 60);
    const seconds = String(total % 60).padStart(2, '0');

    return hours > 0 ? `${hours}:${String(minutes).padStart(2, '0')}:${seconds}` : `${minutes}:${seconds}`;
}

export function formatSize(bytes: number): string {
    const units = ['B', 'KB', 'MB', 'GB', 'TB'];
    let size = bytes;
    let unit = 0;
    while (size >= 1024 && unit < units.length - 1) {
        size /= 1024;
        unit++;
    }

    return `${size.toFixed(unit === 0 ? 0 : 1)} ${units[unit]}`;
}

export function formatDate(iso: string | null): string {
    if (!iso) {
        return 'Never';
    }

    return new Date(iso).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' });
}

// Days are stored without a time, so they're shown in UTC to stay on the day that was picked.
export function formatDay(iso: string, style: 'long' | 'full' = 'long'): string {
    return new Date(iso).toLocaleDateString(undefined, { dateStyle: style, timeZone: 'UTC' });
}
