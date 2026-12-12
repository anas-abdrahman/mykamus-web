import { Link } from '@inertiajs/react';
import { useEffect, useState } from 'react';

const words = [
    { ar: 'كتاب', ms: 'Buku', en: 'Book' },
    { ar: 'علم', ms: 'Ilmu', en: 'Knowledge' },
    { ar: 'بيت', ms: 'Rumah', en: 'House' },
    { ar: 'ماء', ms: 'Air', en: 'Water' },
    { ar: 'نور', ms: 'Cahaya', en: 'Light' },
    { ar: 'سلام', ms: 'Damai', en: 'Peace' },
    { ar: 'قلم', ms: 'Pen', en: 'Pen' },
    { ar: 'شمس', ms: 'Matahari', en: 'Sun' },
];

/** One word at a time, in the three languages, changing by itself. Press it to look the word up. */
export default function WordShowcase() {
    const [index, setIndex] = useState(0);

    useEffect(() => {
        if (matchMedia('(prefers-reduced-motion: reduce)').matches) return;

        const timer = setInterval(() => setIndex((current) => (current + 1) % words.length), 3200);

        return () => clearInterval(timer);
    }, []);

    const word = words[index];

    return (
        <Link className="showcase" href="/" data={{ query: word.ar, language: 'ar' }} aria-label={`Look up ${word.en}`}>
            <span className="sc-ar" lang="ar" dir="rtl" key={`a${index}`}>
                {word.ar}
            </span>
            <span className="sc-tr" key={`t${index}`}>
                <b>{word.ms}</b> · {word.en}
            </span>
        </Link>
    );
}
