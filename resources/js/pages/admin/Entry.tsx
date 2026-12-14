import { Link } from '@inertiajs/react';
import { ArrowLeft } from 'lucide-react';
import { useState } from 'react';

import CorrectionForm from '@/components/admin/CorrectionForm';
import Frame, { useStaff } from '@/components/admin/Frame';
import History from '@/components/admin/History';
import PendingRevision from '@/components/admin/PendingRevision';
import StatusBadge from '@/components/admin/StatusBadge';
import Relations, { type Relation } from '@/components/admin/Relations';
import Reports from '@/components/admin/Reports';
import WordSummary from '@/components/admin/WordSummary';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import type { People, Report, Revision, Words } from '@/lib/admin';

type Props = {
    /** Empty while a new word is being written. */
    id: number | null;
    entry: Words | null;
    open: Revision | null;
    history: Revision[];
    people: People;
    reports: Report[];
    suggestion: { malay: string; english: string } | null;
    relations: Relation[];
};

const blank: Words = {
    arabic: '',
    form: '',
    malay: '',
    english: '',
    word_type: '',
    root: '',
    plural: '',
    examples: [],
    hidden: false,
};

export default function Entry({ id, entry, open, history, people, reports, suggestion, relations }: Props) {
    const [dirty, setDirty] = useState(false);
    const canEdit = useStaff()?.can_edit ?? false;
    // A word that was never published is stored empty and hidden until it is.
    const current = entry && entry.arabic !== '' ? entry : null;
    const original = history.find((revision) => revision.version === null) ?? null;

    return (
        <Frame>
            <div className="flex flex-wrap items-center gap-2">
                <Button asChild variant="outline" size="sm">
                    <Link href="/admin">
                        <ArrowLeft />
                        Senarai
                    </Link>
                </Button>
                <span className="text-muted-foreground mr-auto text-sm">
                    {id === null ? 'Perkataan baru' : `Entri #${id}`}
                </span>
                {open && <StatusBadge status={open.status} />}
                {current?.hidden && <Badge variant="destructive">Disembunyikan</Badge>}
            </div>

            <Reports reports={reports} />

            {current && (
                <Card>
                    <CardHeader>
                        <CardTitle>Dalam kamus sekarang</CardTitle>
                    </CardHeader>
                    <CardContent>
                        <WordSummary words={current} />
                    </CardContent>
                </Card>
            )}

            {current && id !== null && <Relations key={id} id={id} relations={relations} canEdit={canEdit} />}

            {canEdit && (
                <CorrectionForm
                    key={id ?? 'new'}
                    id={id}
                    action={id === null ? '/admin/entries' : `/admin/entries/${id}/revision`}
                    title={id === null ? 'Perkataan baru' : 'Pembetulan'}
                    start={open?.content ?? current ?? blank}
                    note={open?.note ?? ''}
                    original={original?.content ?? null}
                    suggestion={open ? null : suggestion}
                    onDirty={setDirty}
                />
            )}

            {open && <PendingRevision revision={open} people={people} dirty={dirty} />}

            <History revisions={history} people={people} />
        </Frame>
    );
}
