import { router, usePage } from '@inertiajs/react';
import { markRestored } from '../lib/trashed';

export default function Status() {
    const page = usePage();
    const message = page.flash.status ?? page.props.status;
    const trashed = page.flash.trashed;

    if (typeof message !== 'string' || message === '') {
        return null;
    }

    return (
        <p
            role="status"
            className="flex items-center justify-between gap-3 velvet-surface rounded-2xl px-4 py-3 text-sm text-mauve"
        >
            {message}
            {trashed && trashed.length > 0 && (
                <button
                    type="button"
                    onClick={() => {
                        markRestored(trashed);
                        router.post('/trash/restorations', { media_item_ids: trashed }, { preserveScroll: true });
                    }}
                    className="min-h-9 shrink-0 satin-rose rounded-full px-4 font-semibold text-night"
                >
                    Undo
                </button>
            )}
        </p>
    );
}
