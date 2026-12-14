import { useEffect, useState } from 'react';

// ChipInput edits a list of names (tags, creators), suggesting existing ones as you type.
export default function ChipInput({
    label,
    kind,
    values,
    onChange,
    placeholder,
}: {
    label: string;
    kind: 'tags' | 'creators' | 'studios' | 'lists' | 'collections';
    values: string[];
    onChange: (values: string[]) => void;
    placeholder?: string;
}) {
    const [text, setText] = useState('');
    const suggestions = useSuggestions(kind, text).filter(
        (name) => !values.some((value) => value.toLowerCase() === name.toLowerCase()),
    );

    const add = (name: string) => {
        const clean = name.trim().replace(/\s+/g, ' ');
        if (clean && !values.some((value) => value.toLowerCase() === clean.toLowerCase())) {
            onChange([...values, clean]);
        }
        setText('');
    };

    return (
        <div className="flex flex-col gap-1.5">
            <span className="text-sm font-medium text-mauve">{label}</span>
            <div className="flex flex-wrap items-center gap-1.5 rounded-2xl border border-plum-700 bg-plum-950 p-2 focus-within:border-rose">
                {values.map((value) => (
                    <span
                        key={value}
                        className="flex items-center gap-1 rounded-full bg-plum-700/70 py-1 pr-1 pl-3 text-sm text-blush"
                    >
                        {value}
                        <button
                            type="button"
                            onClick={() => onChange(values.filter((other) => other !== value))}
                            aria-label={`Remove ${value}`}
                            className="flex size-6 items-center justify-center rounded-full text-mauve hover:bg-white/10 hover:text-rose"
                        >
                            ×
                        </button>
                    </span>
                ))}
                <input
                    value={text}
                    onChange={(event) => setText(event.target.value)}
                    onKeyDown={(event) => {
                        if (event.key === 'Enter' || event.key === ',') {
                            event.preventDefault();
                            add(text);
                        }
                        if (event.key === 'Backspace' && text === '' && values.length > 0) {
                            onChange(values.slice(0, -1));
                        }
                    }}
                    onBlur={() => add(text)}
                    aria-label={label}
                    placeholder={values.length === 0 ? placeholder : ''}
                    className="min-h-8 min-w-24 flex-1 bg-transparent px-2 text-base text-blush placeholder:text-mauve-dim focus:outline-none"
                />
            </div>
            {suggestions.length > 0 && (
                <ul className="flex flex-wrap gap-1.5" aria-label={`Suggested ${label.toLowerCase()}`}>
                    {suggestions.map((name) => (
                        <li key={name}>
                            <button
                                type="button"
                                onMouseDown={(event) => event.preventDefault()}
                                onClick={() => add(name)}
                                className="rounded-full border border-plum-700 px-3 py-1 text-sm text-mauve hover:border-rose hover:text-rose"
                            >
                                + {name}
                            </button>
                        </li>
                    ))}
                </ul>
            )}
        </div>
    );
}

export function useSuggestions(kind: string, text: string): string[] {
    const [names, setNames] = useState<string[]>([]);

    useEffect(() => {
        const q = text.trim();
        if (q === '') {
            setNames([]);
            return;
        }
        const controller = new AbortController();
        const timer = setTimeout(() => {
            fetch(`/suggestions?kind=${kind}&q=${encodeURIComponent(q)}`, {
                headers: { Accept: 'application/json' },
                signal: controller.signal,
            })
                .then((response) => (response.ok ? response.json() : []))
                .then(setNames)
                .catch(() => {});
        }, 150);

        return () => {
            clearTimeout(timer);
            controller.abort();
        };
    }, [kind, text]);

    return names;
}
