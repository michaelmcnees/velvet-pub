import { Head } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import AppLayout from '../../layouts/AppLayout';

const defaults = {
    what: ['Kiss', 'Lick', 'Massage', 'Tease', 'Nibble', 'Blow on'],
    where: ['Neck', 'Lips', 'Inner thighs', 'Back', 'Ears', 'Your choice'],
};

type Faces = typeof defaults;

function load(): Faces {
    try {
        const saved = JSON.parse(localStorage.getItem('velvet.dice') ?? '');
        if (Array.isArray(saved.what) && Array.isArray(saved.where)) return saved;
    } catch {
        // Nothing saved yet.
    }
    return defaults;
}

const pick = (faces: string[]) => faces[Math.floor(Math.random() * faces.length)];

export default function Dice() {
    const [faces, setFaces] = useState<Faces>(defaults);
    const [shown, setShown] = useState({ what: defaults.what[0], where: defaults.where[0] });
    const [rolling, setRolling] = useState(false);
    const [editing, setEditing] = useState(false);

    useEffect(() => {
        const saved = load();
        setFaces(saved);
        setShown({ what: saved.what[0], where: saved.where[0] });
    }, []);

    const roll = () => {
        if (rolling) return;
        setRolling(true);
        let ticks = 0;
        const timer = setInterval(() => {
            setShown({ what: pick(faces.what), where: pick(faces.where) });
            ticks += 1;
            if (ticks >= 10) {
                clearInterval(timer);
                setRolling(false);
                navigator.vibrate?.(30);
            }
        }, 70);
    };

    const save = (next: Faces) => {
        setFaces(next);
        localStorage.setItem('velvet.dice', JSON.stringify(next));
    };

    const die = (value: string) => (
        <div
            className={`flex aspect-square items-center justify-center rounded-[2rem] satin-rose p-4 text-center font-serif text-3xl leading-tight text-night shadow-xl transition-transform duration-100 ${rolling ? 'scale-95 rotate-3' : ''}`}
        >
            {value}
        </div>
    );

    return (
        <AppLayout back="/together/games" title="Dice">
            <Head title="Dice" />
            <button
                type="button"
                onClick={roll}
                className="grid grid-cols-2 gap-4 text-left"
                aria-label={`Roll the dice. Showing ${shown.what} and ${shown.where}`}
            >
                {die(shown.what)}
                {die(shown.where)}
            </button>
            <button
                type="button"
                onClick={roll}
                className="min-h-14 satin-rose rounded-full text-lg font-semibold text-night"
            >
                Roll
            </button>

            <button
                type="button"
                onClick={() => setEditing(!editing)}
                className="self-start text-sm text-mauve hover:text-rose"
            >
                {editing ? 'Done' : 'Write your own faces'}
            </button>
            {editing && (
                <div className="grid gap-4 sm:grid-cols-2">
                    {(['what', 'where'] as const).map((side) => (
                        <fieldset key={side} className="flex flex-col gap-2">
                            <legend className="mb-1 text-sm font-medium text-mauve">
                                {side === 'what' ? 'What' : 'Where'}
                            </legend>
                            {faces[side].map((face, index) => (
                                <input
                                    key={index}
                                    value={face}
                                    maxLength={40}
                                    onChange={(event) =>
                                        save({
                                            ...faces,
                                            [side]: faces[side].map((old, i) =>
                                                i === index ? event.target.value : old,
                                            ),
                                        })
                                    }
                                    className="h-11 rounded-2xl border border-plum-700 bg-plum-950 px-4 text-base text-blush focus:border-rose focus:outline-none"
                                />
                            ))}
                        </fieldset>
                    ))}
                    <button
                        type="button"
                        onClick={() => save(defaults)}
                        className="self-start text-sm text-mauve-dim hover:text-mauve"
                    >
                        Back to the original faces
                    </button>
                </div>
            )}
        </AppLayout>
    );
}
