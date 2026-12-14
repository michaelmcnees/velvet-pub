import { router } from '@inertiajs/react';
import { useState } from 'react';
import { markTrashed } from '../lib/trashed';
import ChipInput from './ChipInput';
import HeatPicker from './HeatPicker';
import type { Explicitness } from '../types';
import StarPicker from './StarPicker';

type Panel = 'tags' | 'creators' | 'studio' | 'rating' | 'heat' | 'list' | 'collection' | null;

// SelectionBar acts on every selected photo and video at once.
export default function SelectionBar({ ids, onDone }: { ids: number[]; onDone: () => void }) {
    const [panel, setPanel] = useState<Panel>(null);
    const [names, setNames] = useState<string[]>([]);
    const [removing, setRemoving] = useState<string[]>([]);
    const [stars, setStars] = useState(0);
    const [heat, setHeat] = useState<Explicitness | 'auto' | ''>('');
    const [busy, setBusy] = useState(false);

    const open = (next: Panel) => {
        setPanel(panel === next ? null : next);
        setNames([]);
        setRemoving([]);
        setStars(0);
        setHeat('');
    };

    const finish = { preserveScroll: true, preserveState: true, onFinish: () => setBusy(false) };

    const apply = () => {
        setBusy(true);
        if (panel === 'list' || panel === 'collection') {
            router.post(
                panel === 'list' ? '/lists' : '/collections',
                { name: names[0], media_item_ids: ids },
                {
                    ...finish,
                    onSuccess: onDone,
                },
            );
            return;
        }

        const changes: Record<string, string | number | number[] | string[]> = { media_item_ids: ids };
        if (panel === 'tags') Object.assign(changes, { add_tags: names, remove_tags: removing });
        if (panel === 'creators') changes.add_creators = names;
        if (panel === 'studio') changes.studio = names[0] ?? '';
        if (panel === 'rating') changes.rating = stars;
        if (panel === 'heat') changes.explicitness = heat;
        router.put('/media/batch', changes, { ...finish, onSuccess: onDone });
    };

    const trash = () => {
        router.post(
            '/trash',
            { media_item_ids: ids },
            {
                preserveScroll: true,
                reset: ['items'],
                onSuccess: () => {
                    markTrashed(ids);
                    onDone();
                },
                onFinish: () => setBusy(false),
            },
        );
    };

    const actions: { panel: Exclude<Panel, null>; label: string }[] = [
        { panel: 'tags', label: 'Tags' },
        { panel: 'creators', label: 'Creators' },
        { panel: 'studio', label: 'Studio' },
        { panel: 'rating', label: 'Rating' },
        { panel: 'heat', label: 'Heat' },
        { panel: 'list', label: 'Add to list' },
        { panel: 'collection', label: 'Add to collection' },
    ];

    return (
        <div className="fixed inset-x-3 bottom-[max(0.75rem,env(safe-area-inset-bottom))] z-30 mx-auto flex max-w-2xl flex-col gap-3 velvet-surface rounded-3xl border border-plum-700/70 p-3 shadow-2xl lg:left-64 lg:ml-auto lg:mr-auto">
            {panel && (
                <div className="flex flex-col gap-3 px-2 pt-1">
                    {panel === 'tags' && (
                        <>
                            <ChipInput label="Add tags" kind="tags" values={names} onChange={setNames} />
                            <ChipInput label="Remove tags" kind="tags" values={removing} onChange={setRemoving} />
                        </>
                    )}
                    {panel === 'creators' && (
                        <ChipInput label="Add creators" kind="creators" values={names} onChange={setNames} />
                    )}
                    {panel === 'studio' && (
                        <ChipInput
                            label="Set studio (leave empty to clear it)"
                            kind="studios"
                            values={names}
                            onChange={(values) => setNames(values.slice(-1))}
                        />
                    )}
                    {panel === 'rating' && (
                        <div className="flex flex-col gap-1.5">
                            <span className="text-sm font-medium text-mauve">Set rating (none clears it)</span>
                            <StarPicker value={stars} onChange={setStars} />
                        </div>
                    )}
                    {panel === 'heat' && (
                        <div className="flex flex-col gap-1.5">
                            <span className="text-sm font-medium text-mauve">
                                Set how explicit these are. Auto lets Velvet decide again.
                            </span>
                            <HeatPicker value={heat} onChange={setHeat} />
                        </div>
                    )}
                    {panel === 'collection' && (
                        <ChipInput
                            label="Collection name (a new name makes a new collection)"
                            kind="collections"
                            values={names}
                            onChange={(values) => setNames(values.slice(-1))}
                        />
                    )}
                    {panel === 'list' && (
                        <ChipInput
                            label="List name (a new name makes a new list)"
                            kind="lists"
                            values={names}
                            onChange={(values) => setNames(values.slice(-1))}
                        />
                    )}
                    <button
                        type="button"
                        onClick={apply}
                        disabled={
                            busy ||
                            ((panel === 'list' || panel === 'collection') && names.length === 0) ||
                            (panel === 'heat' && heat === '')
                        }
                        className="min-h-11 satin-rose rounded-full text-sm font-semibold text-night disabled:opacity-50"
                    >
                        Apply to {ids.length} {ids.length === 1 ? 'item' : 'items'}
                    </button>
                </div>
            )}
            <div scroll-region="" className="flex items-center gap-1.5 overflow-x-auto">
                {actions.map((action) => (
                    <button
                        key={action.panel}
                        type="button"
                        onClick={() => open(action.panel)}
                        aria-expanded={panel === action.panel}
                        disabled={ids.length === 0}
                        className="flex min-h-10 shrink-0 items-center rounded-full border border-plum-700 px-4 text-sm font-medium text-blush hover:border-rose disabled:opacity-40 aria-expanded:border-rose aria-expanded:text-rose"
                    >
                        {action.label}
                    </button>
                ))}
                <button
                    type="button"
                    onClick={() => router.get('/together/diary/create', { media: ids.slice(0, 24) })}
                    disabled={ids.length === 0}
                    className="flex min-h-10 shrink-0 items-center rounded-full border border-plum-700 px-4 text-sm font-medium text-blush hover:border-rose disabled:opacity-40"
                >
                    Add to diary
                </button>
                <button
                    type="button"
                    onClick={trash}
                    disabled={busy || ids.length === 0}
                    className="ml-auto flex min-h-10 shrink-0 items-center rounded-full border border-plum-700 px-4 text-sm font-medium text-mauve hover:border-danger hover:text-danger disabled:opacity-40"
                >
                    Trash
                </button>
            </div>
        </div>
    );
}
