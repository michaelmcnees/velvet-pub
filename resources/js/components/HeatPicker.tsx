import type { Explicitness } from '../types';

export const levels: { value: Explicitness; label: string }[] = [
    { value: 'clothed', label: 'Clothed' },
    { value: 'suggestive', label: 'Suggestive' },
    { value: 'nude', label: 'Nude' },
    { value: 'explicit', label: 'Explicit' },
];

// HeatPicker pins an explicitness level by hand; Auto hands the choice back to the classifier.
export default function HeatPicker({
    value,
    detected,
    onChange,
}: {
    value: Explicitness | 'auto' | '';
    detected?: Explicitness | null;
    onChange: (value: Explicitness | 'auto') => void;
}) {
    const auto = detected ? `Auto (${levels.find((level) => level.value === detected)?.label})` : 'Auto';

    return (
        <div role="radiogroup" className="flex flex-wrap gap-2">
            {[{ value: 'auto' as const, label: auto }, ...levels].map((option) => (
                <button
                    key={option.value}
                    type="button"
                    role="radio"
                    aria-checked={value === option.value}
                    onClick={() => onChange(option.value)}
                    className="flex min-h-11 items-center rounded-full border border-plum-700 px-4 text-sm text-blush aria-checked:border-transparent aria-checked:satin-rose aria-checked:font-semibold aria-checked:text-night"
                >
                    {option.label}
                </button>
            ))}
        </div>
    );
}
