import { Link } from '@inertiajs/react';

import type { Line } from '@/lib/admin';

/** A list of entries, each opening its editor. */
export default function LineList({ lines }: { lines: Line[] }) {
    return (
        <div className="divide-y">
            {lines.map((entry) => (
                <Link
                    key={entry.id}
                    href={`/admin/entries/${entry.id}`}
                    className="hover:bg-accent -mx-2 flex items-center gap-3 rounded-md px-2 py-2"
                >
                    <span className="text-muted-foreground w-16 text-xs">#{entry.id}</span>
                    <span className="min-w-0 flex-1">
                        <span className="block font-medium break-words">{entry.malay || 'tiada Melayu'}</span>
                        <span className="text-muted-foreground block text-sm break-words">
                            {entry.english || 'tiada English'}
                        </span>
                    </span>
                    <span className="font-arabic text-2xl" lang="ar" dir="rtl">
                        {entry.arabic}
                    </span>
                </Link>
            ))}
        </div>
    );
}
