import { readdirSync, readFileSync } from 'node:fs';
import { expect, test } from 'vite-plus/test';

import { textFor } from './text';

const root = new URL('../../../', import.meta.url);

const goFiles = ['modules/community', 'handlers'].flatMap((folder) =>
    readdirSync(new URL(`${folder}/`, root), { recursive: true, encoding: 'utf8' })
        .filter((name) => name.endsWith('.go'))
        .map((name) => readFileSync(new URL(`${folder}/${name}`, root), 'utf8')),
);

test('every translated server message is one the server still sends', () => {
    for (const message of Object.keys(textFor('ms').server)) {
        expect(
            goFiles.some((source) => source.includes(`"${message}"`)),
            message,
        ).toBe(true);
    }
});

test('account pages are in Malay unless the server says otherwise', () => {
    expect(textFor(undefined).signIn).toBe('Log masuk');
    expect(textFor('en').signIn).toBe('Sign in');
});
