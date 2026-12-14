import type { Toy } from '../types';

export function toyPhoto(toy: Toy): string | null {
    return toy.photo_path ? `/together/toys/${toy.id}/photo?v=${encodeURIComponent(toy.updated_at)}` : null;
}

export const kindLabels: Record<string, string> = {
    vibrator: 'Vibrator',
    wand: 'Wand',
    dildo: 'Dildo',
    plug: 'Plug',
    ring: 'Ring',
    stroker: 'Stroker',
    restraints: 'Restraints',
    impact: 'Impact',
    lingerie: 'Lingerie',
    other: 'Other',
};

export const materialLabels: Record<string, string> = {
    silicone: 'Silicone',
    glass: 'Glass',
    steel: 'Stainless steel',
    abs: 'ABS plastic',
    tpe: 'TPE / jelly',
    leather: 'Leather',
    fabric: 'Fabric',
    other: 'Other',
};

// General care for each material, shown until someone writes their own notes.
export const careByMaterial: Record<string, string> = {
    silicone:
        'Wash with warm water and mild unscented soap, or boil for a few minutes if there is no motor. Use water-based lube; silicone lube can damage it. Store apart from other toys.',
    glass: 'Wash with warm soapy water; it can be boiled or put on the dishwasher top rack. Any lube works. Check for chips before each use.',
    steel: 'Wash with warm soapy water or boil. Any lube works. Warm or chill it in water first if you like.',
    abs: 'Wipe or wash with warm soapy water, keeping water away from charging ports. Any lube works.',
    tpe: 'Porous, so wash well with warm soapy water after every use and let it dry fully. Water-based lube only, and keep it to one person or use a condom.',
    leather:
        'Wipe with a damp cloth, let it air dry away from heat, and condition it now and then. Keep it away from lube and oils.',
    fabric: 'Hand wash or use a delicates bag on a cold cycle, then air dry.',
};

export function lastUsed(day: string | null): string {
    if (!day) return 'Not used yet';
    const days = Math.round((Date.now() - Date.parse(day.slice(0, 10))) / 86_400_000);
    if (days <= 0) return 'Used today';
    if (days === 1) return 'Used yesterday';
    if (days < 30) return `Used ${days} days ago`;
    const months = Math.round(days / 30);
    return months < 12 ? `Used ${months} month${months === 1 ? '' : 's'} ago` : 'Used over a year ago';
}

export function price(toy: Toy): string | null {
    if (toy.price_cents === null) return null;
    try {
        return new Intl.NumberFormat(undefined, { style: 'currency', currency: toy.currency ?? 'USD' }).format(
            toy.price_cents / 100,
        );
    } catch {
        return (toy.price_cents / 100).toFixed(2);
    }
}

export function recentlyDropped(toy: Toy): boolean {
    return toy.price_dropped_at !== null && Date.now() - Date.parse(toy.price_dropped_at) < 14 * 86_400_000;
}
