import type { Words } from '@/lib/admin';

export default function WordSummary({ words }: { words: Words }) {
    const facts = [words.word_type, words.root && `akar ${words.root}`, words.plural && `jamak ${words.plural}`]
        .filter(Boolean)
        .join(' · ');

    return (
        <div className="space-y-1">
            <p className="font-arabic text-3xl leading-loose" lang="ar" dir="rtl">
                {words.arabic}
                {words.form && ` : ${words.form}`}
            </p>
            <p className="font-medium">{words.malay || <i className="text-muted-foreground">tiada Melayu</i>}</p>
            <p className="text-muted-foreground text-sm">{words.english || 'tiada English'}</p>
            {facts && <p className="text-muted-foreground text-xs">{facts}</p>}
            {words.examples.map((example, index) => (
                <p key={index} className="text-muted-foreground border-l-2 pl-3 text-sm">
                    <span className="font-arabic text-foreground block text-lg" lang="ar" dir="rtl">
                        {example.arabic}
                    </span>
                    {[example.malay, example.english].filter(Boolean).join(' · ')}
                </p>
            ))}
        </div>
    );
}
