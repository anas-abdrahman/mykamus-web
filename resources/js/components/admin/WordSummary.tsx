import type { Words } from '@/lib/admin';

export default function WordSummary({ words }: { words: Words }) {
    return (
        <div className="space-y-1">
            <p className="font-arabic text-3xl leading-loose" lang="ar" dir="rtl">
                {words.arabic}
                {words.form && ` : ${words.form}`}
            </p>
            <p className="font-medium">{words.malay || <i className="text-muted-foreground">tiada Melayu</i>}</p>
            <p className="text-muted-foreground text-sm">{words.english || 'tiada English'}</p>
        </div>
    );
}
