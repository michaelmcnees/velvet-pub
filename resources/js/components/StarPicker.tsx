export default function StarPicker({ value, onChange }: { value: number; onChange: (stars: number) => void }) {
    return (
        <div className="flex items-center gap-1" role="radiogroup" aria-label="Rating">
            {[1, 2, 3, 4, 5].map((star) => (
                <button
                    key={star}
                    type="button"
                    role="radio"
                    aria-checked={value === star}
                    aria-label={`${star} ${star === 1 ? 'star' : 'stars'}`}
                    onClick={() => onChange(value === star ? 0 : star)}
                    className={`flex size-11 items-center justify-center text-2xl transition-colors ${star <= value ? 'text-rose' : 'text-plum-600 hover:text-mauve-dim'}`}
                >
                    ★
                </button>
            ))}
        </div>
    );
}
