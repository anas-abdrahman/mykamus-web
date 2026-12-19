import { Link, router, useForm, usePage } from '@inertiajs/react';

import CommunityField from '../../components/CommunityField';
import CommunityHead, { type Me } from '../../components/CommunityHead';
import { withLayout } from '../../components/Layout';
import { useText } from '../../lib/text';

type Summary = { code: string; title: string; words: number; hidden: boolean; reports: string };

type Props = { lists: Summary[]; reported: Summary[] };

export default function Lists({ lists, reported }: Props) {
    const { me, community } = usePage().props as { me?: Me; community?: boolean };
    const { text, locale } = useText();
    const form = useForm({ title: '', description: '' });

    return (
        <section className="page community" lang={locale}>
            <CommunityHead title={text.lists} back={community ? '/community' : '/'} />
            <p className="intro">{text.listsIntro}</p>
            <form
                className="card community-form"
                onSubmit={(event) => {
                    event.preventDefault();
                    form.post('/community/lists');
                }}
            >
                <CommunityField
                    label={text.newList}
                    hint={text.newListHint}
                    required
                    value={form.data.title}
                    onChange={(value) => form.setData('title', value)}
                />
                <CommunityField
                    label={text.note}
                    value={form.data.description}
                    onChange={(value) => form.setData('description', value)}
                />
                <button type="submit" className="send" disabled={form.processing || me?.accepted === false}>
                    {text.makeList}
                </button>
            </form>

            {lists.map((list) => (
                <Link key={list.code} className="card word-list" href={`/community/lists/${list.code}`}>
                    <b>{list.title}</b>
                    <span>
                        {text.words(list.words)}
                        {list.hidden && text.removedByStaff}
                    </span>
                </Link>
            ))}

            {reported.length > 0 && <h2>{text.reportedLists}</h2>}
            {reported.map((list) => (
                <div key={list.code} className="card word-list">
                    <a href={`/list/${list.code}`}>
                        <b>{list.title}</b>
                    </a>
                    <span>
                        {text.reported} {list.reports}
                        {list.hidden && text.hidden}
                    </span>
                    <div className="moderate">
                        <button
                            type="button"
                            className="soft"
                            onClick={() => router.post(`/community/lists/${list.code}/keep`)}
                        >
                            {text.keep}
                        </button>
                        <button
                            type="button"
                            className="soft"
                            onClick={() => router.post(`/community/lists/${list.code}/remove`)}
                        >
                            {text.remove}
                        </button>
                    </div>
                </div>
            ))}
        </section>
    );
}

Lists.layout = withLayout;
