// Going back from the viewer restores the grid from browser history, as it was before anything
// was trashed, so grids hide what was trashed during this visit.
const trashed = new Set<number>();

export const markTrashed = (ids: number[]) => ids.forEach((id) => trashed.add(id));
export const markRestored = (ids: number[]) => ids.forEach((id) => trashed.delete(id));
export const isTrashed = (id: number) => trashed.has(id);
