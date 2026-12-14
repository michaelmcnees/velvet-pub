import { Head, Link, usePage } from '@inertiajs/react';
import AppLayout from '../../layouts/AppLayout';

interface Tool {
    href: string;
    title: string;
    blurb: string;
    note?: string;
    urgent?: boolean;
}

export default function ManageIndex({ trashed }: { trashed: number }) {
    const { auth, activity } = usePage().props;
    const admin = auth.permissions.libraries.manage;
    const failed = activity?.failed ?? 0;

    const tools: Tool[] = [
        ...(admin
            ? [
                  {
                      href: '/libraries',
                      title: 'Libraries',
                      blurb: 'Add folders, rescan them, and choose what their folders mean.',
                  },
                  {
                      href: '/processing',
                      title: 'Processing',
                      blurb: 'See queued and running work, and retry or stop files that got stuck.',
                      note: failed > 0 ? `${failed.toLocaleString()} failed` : undefined,
                      urgent: failed > 0,
                  },
                  {
                      href: '/whisparr',
                      title: 'Whisparr',
                      blurb: 'Request scenes and performers, and bring finished downloads into Velvet.',
                  },
                  {
                      href: '/redgifs',
                      title: 'RedGIFs',
                      blurb: 'Choose the library that posts saved from Following download into.',
                  },
              ]
            : []),
        {
            href: '/duplicates',
            title: 'Duplicates',
            blurb: 'Find exact and look-alike copies, keep the best one, and fold the rest into it.',
        },
        {
            href: '/trash',
            title: 'Trash',
            blurb: 'Files you removed, kept for 30 days in case you change your mind.',
            note: trashed > 0 ? `${trashed.toLocaleString()} files` : undefined,
        },
        ...(auth.permissions.users.manage
            ? [{ href: '/users', title: 'People', blurb: 'Invite people to Velvet and remove access.' }]
            : []),
    ];

    return (
        <AppLayout title="Manage">
            <Head title="Manage" />
            <ul className="grid gap-3 sm:grid-cols-2">
                {tools.map((tool) => (
                    <li key={tool.href}>
                        <Link
                            href={tool.href}
                            className="flex h-full flex-col gap-2 velvet-surface rounded-3xl p-5 transition-colors hover:border-rose/60"
                        >
                            <span className="flex items-baseline justify-between gap-3">
                                <span className="font-serif text-2xl font-medium text-rose">{tool.title}</span>
                                {tool.note && (
                                    <span
                                        className={`shrink-0 text-sm ${tool.urgent ? 'text-danger' : 'text-mauve-dim'}`}
                                    >
                                        {tool.note}
                                    </span>
                                )}
                            </span>
                            <span className="text-sm leading-relaxed text-mauve">{tool.blurb}</span>
                        </Link>
                    </li>
                ))}
            </ul>
        </AppLayout>
    );
}
