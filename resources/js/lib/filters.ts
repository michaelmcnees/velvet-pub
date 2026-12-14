import type { MediaFilters } from '../types';

// Only non-default values go in the URL, so plain pages keep plain links.
export function filterParams(
    filters: Partial<MediaFilters>,
    omit: (keyof MediaFilters)[] = [],
): Record<string, string> {
    const params: Record<string, string> = {};
    for (const [key, value] of Object.entries(filters)) {
        if (value && !omit.includes(key as keyof MediaFilters)) {
            params[key] = String(value);
        }
    }

    return params;
}

export function filterQuery(filters: Partial<MediaFilters>, omit: (keyof MediaFilters)[] = []): string {
    const query = new URLSearchParams(filterParams(filters, omit)).toString();

    return query ? `?${query}` : '';
}
