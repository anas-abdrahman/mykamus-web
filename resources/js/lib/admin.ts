import type { Entry } from './types';

export type Staff = { name: string; role: 'admin' | 'teacher'; can_edit: boolean };

export type RevisionStatus = 'draft' | 'reviewed' | 'published';

export type Words = Pick<Entry, 'arabic' | 'form' | 'malay' | 'english'>;

export type Revision = Words & {
    id: number;
    entry_id: number;
    hidden: boolean;
    note: string | null;
    status: RevisionStatus;
    version: number | null;
    author_id: number;
    reviewer_id: number | null;
    publisher_id: number | null;
    updated_at: string;
};

/** Staff names by id. */
export type People = Record<string, string>;

export const statusNames: Record<RevisionStatus, string> = { draft: 'Draf', reviewed: 'Disemak', published: 'Terbit' };

export function nameOf(people: People, id: number | null) {
    return id === null ? '' : (people[String(id)] ?? `pengguna ${id}`);
}
