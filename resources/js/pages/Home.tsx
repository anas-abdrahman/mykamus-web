import { Link } from '@inertiajs/react';
import { useEffect, useMemo, useRef, useState } from 'react';

import EntryCard from '../components/EntryCard';
import Icon from '../components/Icon';
import { withLayout } from '../components/Layout';
import SearchCard from '../components/SearchCard';
import WordOrigins from '../components/WordOrigins';
import WordShowcase from '../components/WordShowcase';
import { descendingScores } from '../lib/relevance';
import { type Entry, type Examples, type Lang, type Match, type Synonym } from '../lib/types';

// Words that drift slowly behind the welcome screen: [text, left %, top %, seconds, Arabic?].
const drifting: [string, number, number, number, boolean][] = [
    ['كتاب', 8, 12, 9, true],
    ['Buku', 80, 9, 11, false],
    ['علم', 88, 44, 10, true],
    ['Ilmu', 6, 50, 12, false],
    ['Water', 74, 78, 9, false],
    ['ماء', 14, 80, 11, true],
    ['قلم', 48, 5, 13, true],
    ['Light', 24, 22, 10, false],
];

type Props = {
    query: string;
    language: Lang;
    results: Entry[];
    /** The first phrases of each word in the results, by its id. */
    examples: Record<number, Examples>;
    /** How near each result is to the search, in percent, by its id. */
    relevance: Record<number, Match>;
    /** Meanings the dictionary gives together with the one searched. */
    similar: Synonym[] | null;
    result_count: number;
    next_offset: number | null;
    alternatives: { code: Lang; label: string; count: number }[];
    suggestions: string[];
    today: Entry | null;
    total: number;
    /** Whether an Arabic search also shows the verb a written form comes from (tasrif is switched on). */
    word_forms: boolean;
};

// Searches to try from the welcome screen: [word, language].
const examples: [string, Lang][] = [
    ['كتاب', 'ar'],
    ['Ilmu', 'ms'],
    ['Water', 'en'],
    ['Sekolah', 'ms'],
    ['سلام', 'ar'],
];

export default function Home({
    query,
    language,
    results,
    examples: firstExamples,
    relevance: firstRelevance,
    similar,
    result_count: resultCount,
    next_offset: firstNextOffset,
    alternatives,
    suggestions,
    today,
    total,
    word_forms: wordForms,
}: Props) {
    const hasSearched = query !== '';
    const [shownEntries, setShownEntries] = useState(results);
    const [phraseExamples, setPhraseExamples] = useState(firstExamples);
    const [relevance, setRelevance] = useState(firstRelevance);
    // The percents fall in the order the cards are listed.
    const shownRelevance = useMemo(
        () =>
            descendingScores(
                shownEntries.map((entry) => entry.id),
                relevance,
            ),
        [shownEntries, relevance],
    );
    const [nextOffset, setNextOffset] = useState(firstNextOffset);
    const [isLoadingMore, setIsLoadingMore] = useState(false);
    const [isPinned, setIsPinned] = useState(false);
    const topMarker = useRef<HTMLDivElement>(null);

    // The search box stays at the top while you scroll the results; once you have scrolled, it shrinks to the field only.
    useEffect(() => {
        const marker = topMarker.current;
        if (!hasSearched || !marker) {
            setIsPinned(false);
            return;
        }

        const observer = new IntersectionObserver(([entry]) => setIsPinned(!entry.isIntersecting));
        observer.observe(marker);

        return () => observer.disconnect();
    }, [hasSearched]);

    useEffect(() => {
        setShownEntries(results);
        setPhraseExamples(firstExamples);
        setNextOffset(firstNextOffset);
    }, [results, firstExamples, firstNextOffset]);

    useEffect(() => {
        if (hasSearched) sessionStorage.setItem('lastSearch', location.pathname + location.search);
    }, [hasSearched, query, language]);

    function loadMore() {
        if (nextOffset === null) return;

        setIsLoadingMore(true);
        void fetch(
            `/api/v1/search?query=${encodeURIComponent(query)}&language=${language}&limit=30&offset=${nextOffset}&group=1`,
        )
            .then(
                (response) =>
                    response.json() as Promise<{
                        results: Entry[];
                        examples?: Record<number, Examples>;
                        relevance?: Record<number, Match>;
                        next_offset: number | null;
                    }>,
            )
            .then((page) => {
                setShownEntries((current) => [...current, ...page.results]);
                setPhraseExamples((current) => ({ ...current, ...page.examples }));
                setRelevance((current) => ({ ...current, ...page.relevance }));
                setNextOffset(page.next_offset);
            })
            .finally(() => setIsLoadingMore(false));
    }

    return (
        <>
            {!hasSearched && (
                <div className="drift" aria-hidden="true">
                    {drifting.map(([text, left, top, seconds, isArabic]) => (
                        <span
                            key={text}
                            lang={isArabic ? 'ar' : undefined}
                            className={isArabic ? 'ar' : undefined}
                            style={{ left: `${left}%`, top: `${top}%`, animationDuration: `${seconds}s` }}
                        >
                            {text}
                        </span>
                    ))}
                </div>
            )}
            {hasSearched ? (
                <div className="top-space" ref={topMarker} />
            ) : (
                <section className="welcome">
                    <h1>Welcome!</h1>
                    <p>Search and learn words in three languages.</p>
                    <WordShowcase />
                </section>
            )}

            <div className={hasSearched ? `search-pin ${isPinned ? 'pinned' : ''}` : undefined}>
                <SearchCard query={query} language={language} />
            </div>

            {!hasSearched && (
                <>
                    <div className="shortcuts">
                        <Link href="/favorites">
                            <Icon name="heart" /> Favorites
                        </Link>
                        <Link href="/favorites?tab=history">
                            <Icon name="history" /> History
                        </Link>
                        <Link href="/random">
                            <Icon name="shuffle" /> Random
                        </Link>
                    </div>

                    <div className="try-words">
                        <span>Try</span>
                        {examples.map(([word, code]) => (
                            <Link
                                key={word}
                                href="/"
                                data={{ query: word, language: code }}
                                lang={code}
                                className="chip"
                            >
                                {word}
                            </Link>
                        ))}
                    </div>

                    {today && (
                        <Link className="today" href={`/word/${today.slug}`}>
                            <span className="today-label">Word of the day</span>
                            <span className="today-arabic" lang="ar" dir="rtl">
                                {today.arabic}
                            </span>
                            <span className="today-meaning">{today.malay}</span>
                            <span className="today-english" lang="en">
                                {today.english}
                            </span>
                            <Icon name="next" />
                        </Link>
                    )}

                    <ul className="numbers">
                        <li>
                            <b>{total.toLocaleString('en-US')}</b> words
                        </li>
                        <li>
                            <b>3</b> languages
                        </li>
                        <li>
                            <b>Free</b> for everyone
                        </li>
                    </ul>
                </>
            )}

            {hasSearched && (
                <section className="results">
                    {wordForms && language === 'ar' && <WordOrigins query={query} />}
                    {resultCount === 0 ? (
                        <div className="empty">
                            <div className="orb">
                                <Icon name="search" />
                            </div>
                            <h2>No result found</h2>
                            <p className="q">for “{query}”</p>
                            <p className="sub">Check the spelling or try another word</p>
                            {suggestions.length > 0 && (
                                <>
                                    <p className="try">Did you mean</p>
                                    <div className="alts">
                                        {suggestions.map((word) => (
                                            <Link key={word} href="/" data={{ query: word, language }} preserveState>
                                                {word}
                                            </Link>
                                        ))}
                                    </div>
                                </>
                            )}
                            {alternatives.length > 0 && (
                                <>
                                    <p className="try">Found in another language</p>
                                    <div className="alts">
                                        {alternatives.map((item) => (
                                            <Link
                                                key={item.code}
                                                href="/"
                                                data={{ query, language: item.code }}
                                                preserveState
                                            >
                                                {item.label} <b>{item.count}</b>
                                            </Link>
                                        ))}
                                    </div>
                                </>
                            )}
                        </div>
                    ) : (
                        <p className="count">
                            {resultCount === 1 ? `1 result for “${query}”` : `${resultCount} results for “${query}”`}
                        </p>
                    )}
                    {similar && similar.length > 0 && (
                        <nav className="similar" aria-label="Similar meanings">
                            <span>Similar meanings</span>
                            {similar.map((synonym) => (
                                <Link
                                    key={synonym.text}
                                    className="chip"
                                    href="/"
                                    data={{ query: synonym.text, language }}
                                    title={`Given together with “${query}” · ${Math.round(synonym.nearness * 100)}%`}
                                    lang={language === 'ar' ? 'ar' : undefined}
                                    dir={language === 'ar' ? 'rtl' : undefined}
                                >
                                    {synonym.text}
                                </Link>
                            ))}
                        </nav>
                    )}

                    <div id="list">
                        {shownEntries.map((entry, index) => (
                            <EntryCard
                                key={entry.id}
                                entry={entry}
                                index={index % 30}
                                searchTerm={query}
                                examples={phraseExamples[entry.id]}
                                relevance={shownRelevance[entry.id]}
                                best={index === 0}
                            />
                        ))}
                        {nextOffset !== null && (
                            <button type="button" className="more" onClick={loadMore} disabled={isLoadingMore}>
                                {isLoadingMore ? '…' : 'Load more'}
                            </button>
                        )}
                    </div>
                </section>
            )}
        </>
    );
}

Home.layout = withLayout;
