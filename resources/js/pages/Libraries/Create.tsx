import { Form, Head } from '@inertiajs/react';
import { useState } from 'react';
import Button from '../../components/Button';
import Field from '../../components/Field';
import FolderRuleSelect from '../../components/FolderRuleSelect';
import FolderPicker from '../../components/FolderPicker';
import AppLayout from '../../layouts/AppLayout';
import type { FolderLocation, Library } from '../../types';

export default function CreateLibrary({
    root,
    browse,
    target,
}: {
    root: string;
    browse: FolderLocation;
    target: Library | null;
}) {
    const [name, setName] = useState<string | null>(null);
    const folderName = browse.path.split('/').pop() ?? '';
    const chosen = browse.path ? `${root}/${browse.path}` : root;

    return (
        <AppLayout title={target ? `Add a folder to ${target.name}` : 'Add a library'}>
            <Head title={target ? 'Add a folder' : 'Add a library'} />
            <div className="flex max-w-md flex-col gap-5">
                <section className="flex flex-col gap-2">
                    <h2 className="text-sm font-medium text-mauve">Folder</h2>
                    <FolderPicker root={root} location={browse} />
                </section>

                {target ? (
                    <Form action={`/libraries/${target.id}/locations`} method="post" className="flex flex-col gap-5">
                        {({ errors, processing }) => (
                            <>
                                <input type="hidden" name="path" value={browse.path || '.'} />
                                <p className="velvet-surface rounded-2xl px-4 py-3 text-sm text-mauve">
                                    Adds <span className="font-mono break-all text-blush">{chosen}</span> to{' '}
                                    {target.name}. Its files show up there alongside the rest.
                                    {browse.library && (
                                        <span className="mt-1 block text-danger">
                                            This folder is already part of {browse.library}.
                                        </span>
                                    )}
                                    {errors.path && <span className="mt-1 block text-danger">{errors.path}</span>}
                                </p>
                                <Button type="submit" disabled={processing || browse.library !== null}>
                                    Add folder and scan
                                </Button>
                            </>
                        )}
                    </Form>
                ) : (
                    <Form action="/libraries" method="post" className="flex flex-col gap-5">
                        {({ errors, processing }) => (
                            <>
                                <input type="hidden" name="path" value={browse.path || '.'} />
                                <p className="velvet-surface rounded-2xl px-4 py-3 text-sm text-mauve">
                                    Library folder: <span className="font-mono break-all text-blush">{chosen}</span>
                                    {browse.library && (
                                        <span className="mt-1 block text-danger">
                                            This folder is already the {browse.library} library.
                                        </span>
                                    )}
                                    {errors.path && <span className="mt-1 block text-danger">{errors.path}</span>}
                                </p>
                                <Field
                                    label="Name"
                                    name="name"
                                    value={name ?? folderName}
                                    onChange={(event) => setName(event.target.value)}
                                    placeholder="Favourites"
                                    autoComplete="off"
                                    required
                                    error={errors.name}
                                />
                                <fieldset className="flex flex-col gap-2">
                                    <legend className="mb-2 text-sm font-medium text-mauve">Kind</legend>
                                    <label className="flex min-h-11 items-center gap-3 text-base">
                                        <input
                                            type="radio"
                                            name="kind"
                                            value="general"
                                            defaultChecked
                                            className="size-5 accent-rose"
                                        />
                                        General
                                    </label>
                                    <label className="flex min-h-11 items-start gap-3 text-base">
                                        <input
                                            type="radio"
                                            name="kind"
                                            value="homemade"
                                            className="mt-0.5 size-5 accent-rose"
                                        />
                                        <span>
                                            Homemade
                                            <span className="block text-sm text-mauve-dim">
                                                Kept apart from everything else and never sent to outside services.
                                            </span>
                                        </span>
                                    </label>
                                    {errors.kind && <p className="text-sm text-danger">{errors.kind}</p>}
                                </fieldset>
                                <details className="group flex flex-col gap-2">
                                    <summary className="min-h-11 cursor-pointer content-center text-sm text-mauve-dim">
                                        Advanced
                                    </summary>
                                    <FolderRuleSelect name="folder_rule" error={errors.folder_rule} />
                                </details>
                                <Button type="submit" disabled={processing || browse.library !== null}>
                                    Add and scan
                                </Button>
                            </>
                        )}
                    </Form>
                )}
            </div>
        </AppLayout>
    );
}
