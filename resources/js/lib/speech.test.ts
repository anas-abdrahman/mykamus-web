import { expect, test } from 'vite-plus/test';

import { pickVoice } from './speech';

const voices = [{ lang: 'en-US' }, { lang: 'ms_MY' }, { lang: 'ar-EG' }, { lang: 'AR-sa' }];

test('the voice for exactly that place comes first', () => {
    expect(pickVoice(voices, 'ar-SA')).toBe(voices[3]);
});

test('another voice of the language will do', () => {
    expect(pickVoice([{ lang: 'en-US' }, { lang: 'ar-EG' }], 'ar-SA')?.lang).toBe('ar-EG');
    expect(pickVoice(voices, 'ms-MY')).toBe(voices[1]);
    // Safari and Chrome on a Mac name their Arabic voice for no country at all.
    expect(pickVoice([{ lang: 'en-US' }, { lang: 'ar-001' }], 'ar-SA')?.lang).toBe('ar-001');
});

test('no voice of the language is none', () => {
    expect(pickVoice([{ lang: 'en-US' }, { lang: 'en-GB' }], 'ar-SA')).toBeUndefined();
    expect(pickVoice([], 'ar-SA')).toBeUndefined();
});
