import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { nameOf, type People, type Revision } from '@/lib/admin';

import WordSummary from './WordSummary';

export default function History({ revisions, people }: { revisions: Revision[]; people: People }) {
    if (revisions.length === 0) {
        return null;
    }

    return (
        <Card>
            <CardHeader>
                <CardTitle>History</CardTitle>
            </CardHeader>
            <CardContent className="divide-y">
                {revisions.map((revision) => (
                    <div key={revision.id} className="py-3 first:pt-0 last:pb-0">
                        <p className="text-muted-foreground text-xs">
                            {revision.version === null ? 'Before any change' : `Version ${revision.version}`} ·{' '}
                            {nameOf(people, revision.publisher_id)}
                            {revision.reviewer_id !== null && ` · checked by ${nameOf(people, revision.reviewer_id)}`}
                            {revision.content.hidden && ' · hidden'}
                            {revision.note && ` · ${revision.note}`}
                        </p>
                        <WordSummary words={revision.content} />
                    </div>
                ))}
            </CardContent>
        </Card>
    );
}
