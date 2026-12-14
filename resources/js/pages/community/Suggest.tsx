import { useForm } from '@inertiajs/react';

import CommunityField from '../../components/CommunityField';
import CommunityHead from '../../components/CommunityHead';
import { withLayout } from '../../components/Layout';
import { wordTypes } from '../../lib/types';

type Content = {
    arabic: string;
    malay: string;
    english: string;
    word_type: string;
    root: string;
    plural: string;
};

type Props = { id: number; slug: string; content: Content; locked: boolean };

export default function Suggest({ id, slug, content, locked }: Props) {
    const form = useForm({
        arabic: content.arabic,
        malay: content.malay,
        english: content.english,
        word_type: content.word_type,
        root: content.root,
        plural: content.plural,
        note: '',
    });
    const field = (name: keyof typeof form.data) => ({
        value: form.data[name],
        onChange: (value: string) => form.setData(name, value),
    });

    return (
        <section className="page community">
            <CommunityHead title="Suggest a correction" back={`/word/${slug}`} />
            {locked ? (
                <p className="notice">This word is locked and takes no suggestions.</p>
            ) : (
                <form
                    className="card community-form"
                    onSubmit={(event) => {
                        event.preventDefault();
                        form.post(`/community/words/${id}/suggest`);
                    }}
                >
                    <CommunityField label="Arabic" arabic required {...field('arabic')} />
                    <CommunityField label="Malay" hint="Separate meanings with a comma." {...field('malay')} />
                    <CommunityField label="English" hint="Separate meanings with a comma." {...field('english')} />
                    <label>
                        <span>Word type</span>
                        <select
                            value={form.data.word_type}
                            onChange={(event) => form.setData('word_type', event.target.value)}
                        >
                            <option value="">Not filled in</option>
                            {Object.entries(wordTypes)
                                .filter(([value]) => value !== '')
                                .map(([value, label]) => (
                                    <option key={value} value={value}>
                                        {label}
                                    </option>
                                ))}
                        </select>
                    </label>
                    <CommunityField label="Root" arabic {...field('root')} />
                    <CommunityField label="Plural" arabic {...field('plural')} />
                    <CommunityField label="Why? (where did you check it)" {...field('note')} />
                    <button type="submit" className="send" disabled={form.processing}>
                        Send suggestion
                    </button>
                </form>
            )}
        </section>
    );
}

Suggest.layout = withLayout;
