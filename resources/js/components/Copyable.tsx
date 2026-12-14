import { useState } from 'react';

export default function Copyable({ label, value }: { label: string; value: string }) {
    const [copied, setCopied] = useState(false);

    return (
        <div className="flex flex-col gap-1">
            <span className="text-sm font-medium text-mauve">{label}</span>
            <div className="flex items-center gap-2">
                <code className="min-w-0 flex-1 truncate rounded-2xl bg-plum-900 px-4 py-3 font-mono text-sm text-blush">
                    {value}
                </code>
                <button
                    type="button"
                    onClick={() => {
                        void navigator.clipboard?.writeText(value);
                        setCopied(true);
                    }}
                    className="min-h-11 shrink-0 rounded-full border border-plum-700 px-4 text-sm font-medium text-blush hover:border-rose"
                >
                    {copied ? 'Copied' : 'Copy'}
                </button>
            </div>
        </div>
    );
}
