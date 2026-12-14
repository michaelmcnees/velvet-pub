import type { FolderRule } from '../types';

export const folderRules: { value: FolderRule; label: string; hint: string }[] = [
    { value: 'none', label: 'Nothing', hint: 'Folders are only where files live.' },
    { value: 'creator', label: 'Creator', hint: 'Each top-level folder is a creator.' },
    {
        value: 'creator_shoot',
        label: 'Creator, then shoot',
        hint: 'Top-level folders are creators and anything deeper becomes a collection for that shoot.',
    },
];

export default function FolderRuleSelect({
    value,
    onChange,
    name,
    error,
}: {
    value?: FolderRule;
    onChange?: (rule: FolderRule) => void;
    name?: string;
    error?: string;
}) {
    const hint = folderRules.find((rule) => rule.value === (value ?? 'none'))?.hint;

    return (
        <label className="flex flex-col gap-2">
            <span className="text-sm font-medium text-mauve">Folders mean</span>
            <select
                name={name}
                value={onChange ? value : undefined}
                defaultValue={onChange ? undefined : (value ?? 'none')}
                onChange={(event) => onChange?.(event.target.value as FolderRule)}
                className="min-h-11 rounded-2xl border border-plum-700 bg-plum-900 px-4 text-base text-blush focus:border-rose focus:outline-none"
            >
                {folderRules.map((rule) => (
                    <option key={rule.value} value={rule.value}>
                        {rule.label}
                    </option>
                ))}
            </select>
            {onChange && hint && <span className="text-sm text-mauve-dim">{hint}</span>}
            {error && <span className="text-sm text-danger">{error}</span>}
        </label>
    );
}
