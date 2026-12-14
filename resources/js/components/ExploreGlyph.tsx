import type { Glyph } from '../lib/explore';

// Abstract line-art for each kind of position: two strokes, two people, no figures.
const paths: Record<Glyph, [string, string]> = {
    face: ['M8 30c8 8 24 8 32 0', 'M8 21c8-8 24-8 32 0'],
    top: ['M8 34c10 4 22 4 32 0', 'M24 30c-6-6-6-16 0-22'],
    behind: ['M10 30c6-10 18-12 26-6', 'M14 36c8-8 20-8 26-2'],
    side: ['M8 18c10 6 22 6 32 0', 'M8 28c10 6 22 6 32 0'],
    seated: ['M14 34a10 10 0 1 1 10-10', 'M34 14a10 10 0 1 1-10 10'],
    standing: ['M18 8c-4 10-4 22 0 32', 'M30 8c4 10 4 22 0 32'],
    oral: ['M10 18c6 12 22 12 28 0', 'M14 32c4-6 16-6 20 0'],
    hands: ['M12 30c4-10 10-14 14-10', 'M36 18c-4 10-10 14-14 10'],
};

export default function ExploreGlyph({ glyph, className = '' }: { glyph: Glyph; className?: string }) {
    const [first, second] = paths[glyph];

    return (
        <svg
            viewBox="0 0 48 48"
            fill="none"
            strokeWidth="2.2"
            strokeLinecap="round"
            aria-hidden="true"
            className={className}
        >
            <path d={first} className="stroke-rose" />
            <path d={second} className="stroke-blush/70" />
        </svg>
    );
}
