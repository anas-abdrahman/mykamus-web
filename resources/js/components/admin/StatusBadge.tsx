import { Badge } from '@/components/ui/badge';
import { statusNames, type RevisionStatus } from '@/lib/admin';

const colours: Record<RevisionStatus, string> = {
    draft: 'bg-amber-100 text-amber-900',
    reviewed: 'bg-sky-100 text-sky-900',
    published: 'bg-emerald-100 text-emerald-900',
};

export default function StatusBadge({ status }: { status: RevisionStatus }) {
    return <Badge className={colours[status]}>{statusNames[status]}</Badge>;
}
