import { Head, Link, useForm } from '@inertiajs/react';
import { useState } from 'react';
import Button from '../../components/Button';
import Field from '../../components/Field';
import AppLayout from '../../layouts/AppLayout';
import { careByMaterial, kindLabels, materialLabels, toyPhoto } from '../../lib/toys';
import type { Toy } from '../../types';

interface Props {
    toy: Toy | null;
    wishlist: boolean;
    kinds: string[];
    materials: string[];
}

function Chips({
    legend,
    options,
    labels,
    value,
    onChange,
    error,
}: {
    legend: string;
    options: string[];
    labels: Record<string, string>;
    value: string;
    onChange: (value: string) => void;
    error?: string;
}) {
    return (
        <fieldset className="flex flex-col gap-2">
            <legend className="mb-2 text-sm font-medium text-mauve">{legend}</legend>
            <div className="flex flex-wrap gap-2">
                {options.map((option) => (
                    <button
                        key={option}
                        type="button"
                        aria-pressed={value === option}
                        onClick={() => onChange(value === option ? '' : option)}
                        className="flex min-h-11 items-center rounded-full border border-plum-700 px-4 text-sm text-blush aria-pressed:border-transparent aria-pressed:satin-rose aria-pressed:font-semibold aria-pressed:text-night"
                    >
                        {labels[option] ?? option}
                    </button>
                ))}
            </div>
            {error && <span className="text-sm text-danger">{error}</span>}
        </fieldset>
    );
}

// Each link searches one shop's own site for the toy being added.
const toyShops = [
    {
        label: 'Boutiques',
        shops: [
            { name: 'Good Vibrations', site: 'goodvibes.com' },
            { name: 'Smitten Kitten', site: 'smittenkittenonline.com' },
            { name: 'Spectrum', site: 'spectrumboutique.com' },
            { name: 'Bellesa', site: 'bellesaboutique.com' },
            { name: 'Lovehoney', site: 'lovehoney.com' },
            { name: 'Adam & Eve', site: 'adameve.com' },
        ],
    },
    {
        label: 'Makers',
        shops: [
            { name: 'Lelo', site: 'lelo.com' },
            { name: 'We-Vibe', site: 'we-vibe.com' },
            { name: 'Fun Factory', site: 'funfactory.com' },
            { name: 'Le Wand', site: 'lewandmassager.com' },
            { name: 'Dame', site: 'dame.com' },
            { name: 'njoy', site: 'njoy.com' },
        ],
    },
];

export default function ToyEdit({ toy, wishlist, kinds, materials }: Props) {
    const form = useForm<{
        name: string;
        kind: string;
        brand: string;
        material: string;
        care_notes: string;
        url: string;
        wishlist: boolean;
        private: boolean;
        photo: File | null;
        photo_url: string;
    }>({
        name: toy?.name ?? '',
        kind: toy?.kind ?? '',
        brand: toy?.brand ?? '',
        material: toy?.material ?? '',
        care_notes: toy?.care_notes ?? '',
        url: toy?.url ?? '',
        wishlist: toy?.wishlist ?? wishlist,
        private: toy?.private ?? true,
        photo: null,
        photo_url: '',
    });
    const [lookup, setLookup] = useState<{ busy: boolean; error: string; notice?: string }>({
        busy: false,
        error: '',
    });

    const fillIn = async (link: string = form.data.url) => {
        if (!/^https?:\/\//.test(link)) return;
        setLookup({ busy: true, error: '' });
        try {
            const response = await fetch(`/together/toys/lookup?url=${encodeURIComponent(link)}`, {
                headers: { Accept: 'application/json' },
            });
            const found = await response.json();
            if (!response.ok) {
                setLookup({ busy: false, error: found.error ?? 'Nothing could be read from that page.' });
                return;
            }
            form.setData((data) => ({
                ...data,
                name: found.name || data.name,
                brand: found.brand || data.brand,
                kind: found.kind || data.kind,
                material: found.material || data.material,
                photo_url: data.photo ? '' : found.image || '',
            }));
            if (!form.data.photo && found.image) setPreview(found.image);
            setLookup({
                busy: false,
                error: found.name ? '' : 'That page had no product details. Fill it in by hand.',
                notice: found.name ? (found.notice ?? '') : '',
            });
        } catch {
            setLookup({ busy: false, error: "That shop didn't answer. Fill it in by hand, or try again later." });
        }
    };

    const shopSearch = (site: string) =>
        `https://duckduckgo.com/?q=${encodeURIComponent(`${form.data.name || form.data.brand} site:${site}`)}`;
    const [preview, setPreview] = useState<string | null>(toy ? toyPhoto(toy) : null);

    const submit = (event: React.FormEvent) => {
        event.preventDefault();
        form.post(toy ? `/together/toys/${toy.id}` : '/together/toys', { forceFormData: true });
    };

    const title = toy ? `Edit ${toy.name}` : form.data.wishlist ? 'Add a wish' : 'Add a toy';

    return (
        <AppLayout back="/together/toys" title={title}>
            <Head title={title} />
            <form onSubmit={submit} className="flex max-w-2xl flex-col gap-5">
                <section className="flex flex-col gap-3 velvet-surface rounded-3xl p-4">
                    <div className="flex items-end gap-2">
                        <div className="flex-1">
                            <Field
                                label="Product link"
                                name="url"
                                type="url"
                                inputMode="url"
                                placeholder="Paste a link from any shop"
                                value={form.data.url}
                                onChange={(event) => form.setData('url', event.target.value)}
                                onPaste={(event) => {
                                    const pasted = event.clipboardData.getData('text').trim();
                                    if (pasted) void fillIn(pasted);
                                }}
                                error={form.errors.url}
                            />
                        </div>
                        <button
                            type="button"
                            onClick={() => void fillIn()}
                            disabled={lookup.busy || !form.data.url}
                            className="h-12 shrink-0 satin-rose rounded-full px-5 text-sm font-semibold text-night disabled:opacity-50"
                        >
                            {lookup.busy ? 'Reading…' : 'Fill in'}
                        </button>
                    </div>
                    {lookup.error && <p className="text-sm text-danger">{lookup.error}</p>}
                    {lookup.notice && <p className="text-sm text-mauve">{lookup.notice}</p>}
                    <p className="text-sm text-mauve">
                        Find it at a shop or maker below, copy the product link, and paste it here to fill in the
                        details and photo.
                    </p>
                    {toyShops.map((group) => (
                        <div key={group.label} className="flex flex-wrap items-center gap-1.5 text-sm">
                            <span className="mr-1 text-xs tracking-wide text-mauve-dim uppercase">{group.label}</span>
                            {group.shops.map((shop) => (
                                <a
                                    key={shop.site}
                                    href={shopSearch(shop.site)}
                                    target="_blank"
                                    rel="noreferrer noopener"
                                    className="rounded-full border border-plum-700 px-3 py-1 text-blush hover:border-rose hover:text-rose"
                                >
                                    {shop.name}
                                </a>
                            ))}
                        </div>
                    ))}
                </section>
                <label className="flex cursor-pointer items-center gap-4">
                    <span className="flex size-24 shrink-0 items-center justify-center overflow-hidden rounded-2xl border border-dashed border-plum-700 bg-plum-950 text-xs text-mauve">
                        {preview ? <img src={preview} alt="" className="size-full object-cover" /> : 'Photo'}
                    </span>
                    <span className="flex flex-col gap-1 text-sm text-mauve">
                        <span className="font-medium text-blush">{preview ? 'Change photo' : 'Add a photo'}</span>
                        Snap it with your camera or pick one from your library.
                        {form.errors.photo && <span className="text-danger">{form.errors.photo}</span>}
                    </span>
                    <input
                        type="file"
                        accept="image/*"
                        className="sr-only"
                        onChange={(event) => {
                            const file = event.target.files?.[0] ?? null;
                            form.setData((data) => ({ ...data, photo: file, photo_url: file ? '' : data.photo_url }));
                            setPreview(file ? URL.createObjectURL(file) : toy ? toyPhoto(toy) : null);
                        }}
                    />
                </label>

                <div className="grid gap-4 sm:grid-cols-2">
                    <Field
                        label="Name"
                        name="name"
                        value={form.data.name}
                        onChange={(event) => form.setData('name', event.target.value)}
                        error={form.errors.name}
                        required
                    />
                    <Field
                        label="Brand"
                        name="brand"
                        value={form.data.brand}
                        onChange={(event) => form.setData('brand', event.target.value)}
                        error={form.errors.brand}
                    />
                </div>

                <Chips
                    legend="Type"
                    options={kinds}
                    labels={kindLabels}
                    value={form.data.kind}
                    onChange={(value) => form.setData('kind', value)}
                    error={form.errors.kind}
                />
                <Chips
                    legend="Material"
                    options={materials}
                    labels={materialLabels}
                    value={form.data.material}
                    onChange={(value) => form.setData('material', value)}
                />

                <label className="flex flex-col gap-2">
                    <span className="text-sm font-medium text-mauve">Care notes</span>
                    <textarea
                        value={form.data.care_notes}
                        onChange={(event) => form.setData('care_notes', event.target.value)}
                        rows={4}
                        placeholder={
                            careByMaterial[form.data.material] ?? 'How to clean it, which lube, how to store it'
                        }
                        className="rounded-2xl border border-plum-700 bg-plum-950 px-4 py-3 text-base leading-relaxed text-blush placeholder:text-mauve-dim focus:border-rose focus:outline-none"
                    />
                </label>

                <div className="flex flex-col gap-1">
                    <label className="flex min-h-11 items-center gap-3 text-base text-blush">
                        <input
                            type="checkbox"
                            checked={form.data.wishlist}
                            onChange={(event) => form.setData('wishlist', event.target.checked)}
                            className="size-5 accent-rose"
                        />
                        On the wishlist (not owned yet)
                    </label>
                    <label className="flex min-h-11 items-center gap-3 text-base text-blush">
                        <input
                            type="checkbox"
                            checked={!form.data.private}
                            onChange={(event) => form.setData('private', !event.target.checked)}
                            className="size-5 accent-rose"
                        />
                        Share with everyone in Velvet
                    </label>
                </div>

                <div className="flex items-center gap-4">
                    <Button type="submit" disabled={form.processing}>
                        {toy ? 'Save' : 'Add to toy box'}
                    </Button>
                    <Link
                        href={toy ? `/together/toys/${toy.id}` : '/together/toys'}
                        className="text-sm text-mauve hover:text-rose"
                    >
                        Cancel
                    </Link>
                </div>
            </form>
        </AppLayout>
    );
}
