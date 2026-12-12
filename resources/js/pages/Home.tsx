import { Link } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';

import AppPromo from '../components/AppPromo';
import EntryCard from '../components/EntryCard';
import Icon from '../components/Icon';
import { withLayout } from '../components/Layout';
import SearchCard from '../components/SearchCard';
import WordShowcase from '../components/WordShowcase';
import { type Entry, type Lang } from '../lib/types';

// Words that drift slowly behind the welcome screen: [text, left %, top %, seconds, Arabic?].
const drifting: [string, number, number, number, boolean][] = [
    ['كتاب', 8, 12, 9, true],
    ['Buku', 80, 9, 11, false],
    ['علم', 88, 44, 10, true],
    ['Ilmu', 6, 50, 12, false],
    ['Water', 74, 78, 9, false],
    ['ماء', 14, 80, 11, true],
    ['قلم', 48, 5, 13, true],
    ['Light', 40, 90, 10, false],
];

type Props = {
    query: string;
    language: Lang;
    results: Entry[];
    result_count: number;
    next_offset: number | null;
    alternatives: { code: Lang; label: string; count: number }[];
    suggestions: string[];
};

export default function Home({
    query,
    language,
    results,
    result_count: resultCount,
    next_offset: firstNextOffset,
    alternatives,
    suggestions,
}: Props) {
    const hasSearched = query !== '';
    const [shownEntries, setShownEntries] = useState(results);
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
        setNextOffset(firstNextOffset);
    }, [results, firstNextOffset]);

    useEffect(() => {
        if (hasSearched) sessionStorage.setItem('lastSearch', location.pathname + location.search);
    }, [hasSearched, query, language]);

    function loadMore() {
        if (nextOffset === null) return;

        setIsLoadingMore(true);
        void fetch(
            `/api/v1/search?query=${encodeURIComponent(query)}&language=${language}&limit=30&offset=${nextOffset}`,
        )
            .then((response) => response.json() as Promise<{ results: Entry[]; next_offset: number | null }>)
            .then((page) => {
                setShownEntries((current) => [...current, ...page.results]);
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
                    <AppPromo place="home" />
                </>
            )}

            {hasSearched && (
                <section className="results">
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
                                            <Link key={word} href="/" data={{ query: word, language }}>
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
                                            <Link key={item.code} href="/" data={{ query, language: item.code }}>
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

                    <div id="list">
                        {shownEntries.map((entry, index) => (
                            <EntryCard key={entry.id} entry={entry} index={index % 30} searchTerm={query} />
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
