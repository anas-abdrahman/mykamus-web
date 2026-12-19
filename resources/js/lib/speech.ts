/** Reads words aloud with the browser's own voices. Nothing is sent anywhere. */

type Voice = { lang: string };

/**
 * The voice for a language such as 'ar-SA': one for exactly that place if the device has it, otherwise any voice of the
 * language ('ar-EG' for 'ar-SA'). Browsers write the tag as 'ar-SA', 'ar_SA' or 'ar', in any case.
 */
export function pickVoice<T extends Voice>(voices: readonly T[], lang: string): T | undefined {
    const tag = (value: string) => value.replace('_', '-').toLowerCase();
    const wanted = tag(lang);
    const language = wanted.split('-')[0];
    return (
        voices.find((voice) => tag(voice.lang) === wanted) ??
        voices.find((voice) => tag(voice.lang).split('-')[0] === language)
    );
}

/** What happened: spoken, no speech in this browser, or no voice on the device for the language. */
export type Spoken = 'spoken' | 'unsupported' | 'no-voice';

export function speakAloud(text: string, lang: string): Spoken {
    if (typeof window === 'undefined' || !('speechSynthesis' in window)) return 'unsupported';

    // Some browsers list their voices only after a moment; until then, let the browser choose.
    const voices = speechSynthesis.getVoices();
    const voice = pickVoice(voices, lang);
    if (voices.length > 0 && !voice) return 'no-voice';

    speechSynthesis.cancel();
    const utterance = new SpeechSynthesisUtterance(text);
    utterance.lang = lang;
    if (voice) utterance.voice = voice;
    speechSynthesis.speak(utterance);
    return 'spoken';
}
