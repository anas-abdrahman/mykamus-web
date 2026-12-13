import { router } from '@inertiajs/react';
import { BadgeCheck, Send, Trash2 } from 'lucide-react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { nameOf, type People, type Revision } from '@/lib/admin';

import { useStaff } from './Frame';
import WordSummary from './WordSummary';

type Props = {
    revision: Revision;
    people: People;
    /** The form above has changes that are not saved yet. */
    dirty: boolean;
};

export default function PendingRevision({ revision, people, dirty }: Props) {
    const canEdit = useStaff()?.can_edit ?? false;
    const act = (action: 'review' | 'publish' | 'discard') =>
        router.post(`/admin/revisions/${revision.id}/${action}`, {}, { preserveScroll: true });

    return (
        <Card className="border-amber-300">
            <CardHeader>
                <CardTitle>Menunggu</CardTitle>
            </CardHeader>
            <CardContent className="grid gap-3">
                <WordSummary words={revision.content} />
                <p className="text-muted-foreground text-sm">
                    Ditulis oleh {nameOf(people, revision.author_id)}
                    {revision.reviewer_id !== null && ` · disemak oleh ${nameOf(people, revision.reviewer_id)}`}
                    {revision.content.hidden && ' · akan disembunyikan'}
                </p>
                {dirty && (
                    <p className="text-destructive text-sm">Simpan draf dahulu sebelum mengesahkan atau menerbitkan.</p>
                )}
                <div className="flex flex-wrap gap-2">
                    {revision.status === 'draft' && (
                        <Button variant="secondary" disabled={dirty} onClick={() => act('review')}>
                            <BadgeCheck />
                            Sahkan sudah disemak
                        </Button>
                    )}
                    {canEdit && (
                        <>
                            <Button disabled={dirty} onClick={() => act('publish')}>
                                <Send />
                                Terbitkan
                            </Button>
                            <Button variant="ghost" onClick={() => act('discard')}>
                                <Trash2 />
                                Buang draf
                            </Button>
                        </>
                    )}
                </div>
            </CardContent>
        </Card>
    );
}
